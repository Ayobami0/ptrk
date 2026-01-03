# ptrk
A CLI project tracker for managing project across directories. Designed for my terminal workflow.

## Requirements
- [golang](https://go.dev/doc/install)
- [make](https://www.gnu.org/software/make/)


## Installation
```sh
git clone https://github.com/Ayobami0/ptrk
cd ptrk
make install
```

> [!IMPORTANT]
> It is important to start the daemon. This is a required step in tracking the project directories 

## Shell integration
To allow ptrk access your shell, this bash scripts should be included to your startup file
```sh
# Add this to your shell init file i.e .bashrc, .zshrc
ptrk() {
    [ -f "$HOME/.ptrk/stdlib.sh" ] && source "$HOME/.ptrk/stdlib.sh";
    output="$(command go run main.go "$@")";
    case "$output" in
        __EVAL__*) eval "${output#__EVAL__}";;
        *) printf "%s" "$output";;
    esac
}
# Only outputs explicitly marked with __EVAL__ are executed. Everything else is printed as plain text.
```

## Configuration
`ptrk` uses toml file format and the default file location is in the `$HOME/.ptrk` directory as config.toml
Alternative configuration can be specified with the `-c` flag. See [example.toml](example.toml) for examples
> [!IMPORTANT]
> Also included in the `$HOME/.ptrk` is the `stdlib.sh` file. This is important for the
> proper operation of the program. DO NOT REMOVE OR DELETE IT (unless you know what you are doing).

## Usage
```sh
# Start Daemon
ptrk daemon &

# Track a project
ptrk track 

# Show tracked projects
ptrk show

# Open the last active project
ptrk open

# See usages
ptrk --help

# Short forms are also allowed
ptrk t ~/WORK # track ~/WORK

ptrk s # show

ptrk o 0 # open 0

ptrk d # daemon
```


## Status

`ptrk` is under active development.

## Contributing

Contributions, ideas, and design discussions are welcome.


## License
MIT
