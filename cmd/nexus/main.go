package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
)

type Config map[string]string
type Setups map[string]Setup

type App struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

type Setup struct {
	Name    string         `json:"name"`
	Project string         `json:"project"`
	Apps    map[string]App `json:"apps"`
}

func loadConfig() (Config, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}

	cfgPath := filepath.Join(filepath.Dir(exe), "aliases.json")

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil, err
	}

	var cfg Config
	err = json.Unmarshal(data, &cfg)
	return cfg, err
}

func loadSetups() (Setups, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}

	cfgPath := filepath.Join(filepath.Dir(exe), "setups.json")

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil, err
	}

	var setups Setups
	err = json.Unmarshal(data, &setups)

	return setups, err
}

func listProjects(cfg Config) {
	keys := make([]string, 0, len(cfg))
	for k := range cfg {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		fmt.Printf("%-15s %s\n", k, cfg[k])
	}
}

func launchApps(apps map[string]App, workingDir string) {
	for name, app := range apps {
		cmd := exec.Command(app.Command, app.Args...)
		cmd.Dir = workingDir

		if err := cmd.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to launch %s: %v\n", name, err)
			continue
		}

	}
}

func main() {
	cfg, err := loadConfig()
	if err != nil {
		fmt.Println("Failed to load aliases:", err)
		os.Exit(1)
	}

	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	project := os.Args[1]

	if project == "list" {
		listProjects(cfg)
		return
	}

	path, ok := cfg[project]
	if !ok {
		fmt.Println("Unknown project:", project)
		os.Exit(1)
	}

	if len(os.Args) == 2 {
		fmt.Print(path)
		return
	}

	// Validate setup arguments
	if len(os.Args) != 4 || os.Args[2] != "-s" {
		usage()
		os.Exit(1)
	}

	setupName := os.Args[3]

	// Load setups only when requested
	setups, err := loadSetups()
	if err != nil {
		fmt.Println("Failed to load setups:", err)
		os.Exit(1)
	}

	var selected *Setup

	for _, setup := range setups {
		if setup.Name == setupName && setup.Project == project {
			s := setup
			selected = &s
			break
		}
	}

	if selected == nil {
		fmt.Printf("Setup %q not found for project %q\n", setupName, project)
		os.Exit(1)
	}

	launchApps(selected.Apps, path)
	fmt.Print(path)
}

func usage() {
	fmt.Println("Usage:")
	fmt.Println("  nexus <project>")
	fmt.Println("  nexus <project> -s <setup>")
	fmt.Println("  nexus list")
}
