# Nexus CLI

`nexus` is a small command-line tool written in Go for quickly navigating between directories using configurable aliases. No more typing long `cd` commands or remembering project paths.

It also supports predefined development setups, allowing you to launch a collection of applications associated with a project with a single command.

This is a personal tool. Use at your own risk.

## Setup & Installation

### Prerequisites
- [Go](https://go.dev/doc/install) (1.18 or higher recommended)
- Windows

No Linux support. Go touch grass or something.

### Build and Run

1. Clone or extract the source repository:
```
mkdir nexus
cd nexus
git clone ...
```

2. Build the executable:
```
go build -o nexus-cli.exe ./cmd/nexus
```

3. Configure your project aliases in `aliases.json`:
```
{
    "alias": "Z:\\Path\\to\\your\\Project"
    "proj": "Z:\\Path\\to\\your\\Project\\2"
}
```

4. (Optional) Configure application setups in `setups.json`:
```
{
    "setup_name": {
        "name": "setup",
        "project": "proj",
        "apps": {
            "vscode": {
                "command": "code",
                "args": ["."]
            },
            "docker": {
                "command": "docker",
                "args": ["desktop", "start"]
            }
        }
    }
}
```

Each setup references a project alias defined in `aliases.json`. This avoids duplicating paths across configuration files.

Application definitions use two properties:

- `command`: The executable to launch.
- `args`: An array containing its arguments.

This allows commands with multiple arguments, such as `docker desktop start`, without having to concatenate everything into a single string.

Both configuration files should live alongside the Nexus executable.

## Usage

### Directory Navigation

Simply provide a project alias:

```
nexus project
```

This switches your current terminal directory to the configured project directory.

### Listing Projects

```
nexus list
```

Displays all configured project aliases.

### Application Setups

You can also launch predefined collections of applications using the `-s` flag:

```
nexus proj -s setup
```

This will:

1. Resolve the `proj` project directory.
2. Launch all applications defined in the `setup` setup.
3. Switch your terminal to the `proj` directory.

To summarize:

| Command               | Behavior                               |
| --------------------- | -------------------------------------- |
| `nexus _name_`        | Switchs Dirs                           |
| `nexus list`          | List project aliases                   |
| `nexus proj -s afull` | Switch directory and launch full setup |

## Making Nexus Available Globally

And that's it. Or is it?

You see, the fun part about this little sidequest was really about tinkering with Windows and PowerShell scripting.

Right now, the CLI itself cannot change the working directory of the terminal that launched it. You might think adding it to your PATH through the environment variables would solve this dilemma, but unfortunately, that's not how Windows works.

When you execute a program, it runs in a child process. A child process cannot change the working directory of its parent terminal session.

To work around this, we need a small wrapper script.

### CMD Support

Create a `nexus.cmd` file alongside your executable:

```
@echo off
for /f "delims=" %%i in ('"%~dp0nexus-cli.exe" %*') do (
    cd /d "%%i"
)
```

This script acts as a wrapper around the executable:

- It forwards all arguments to the Nexus CLI.
    
- It captures the directory path returned by the executable.
    
- It changes the current CMD session's working directory.
    

Make sure the directory containing `nexus.cmd` is added to your system PATH.

You can now invoke Nexus from anywhere in CMD.

### PowerShell Support

What if you use PowerShell instead of the ancient CMD?

Fortunately, I also had that question.

PowerShell requires a slightly different approach. Instead of using a `.cmd` wrapper, we can define a function in the PowerShell profile.

First, open your PowerShell profile:

```
notepad $PROFILE
```

Add the following function (adjust the executable path accordingly):

```
function nexus {
    $path = & "A:\Users\user\Tools\nexus-cli.exe" @args

    if ($LASTEXITCODE -eq 0 -and (Test-Path $path -PathType Container)) {
        Set-Location $path
    } else {
        Write-Host $path
    }
}
```

Save the file and reload your profile:

```
. $PROFILE
```

You should now be able to use Nexus directly from PowerShell:

```
nexus auth
nexus auth -s afull
nexus list
```


## Notes

Ok so on the setups feature some stuff may not work pretty well, eg docker mostly, 99% of the programs will open right up if they have a cli to pass commands on (like it should with "docker desktop start") or you provide the correct path to the exe you want. HOWEVER some apps are really icky on the possibility of being opened by a child process thus some PowerShell shenanigans may be required, for example:

```
"docker": {
                "command": "powershell.exe",
                "args": ["-NoProfile","-Command","Start-Process -FilePath 'C:\\Program Files\\Docker\\Docker\\Docker Desktop.exe'"]
            },
```

So if you see some stuff not opening try something like that. Once again, I don't make myself responsable for the correct machine functioning of this piece of slopware on your machine. 

And that's pretty much it.

Happy navigating!