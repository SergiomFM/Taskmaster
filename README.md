# Taskmaster

Taskmaster is a small Go process manager with a daemon and a separate control
shell. The daemon reads a JSON configuration, starts configured programs, and
accepts local control commands over a Unix socket.

## Configuration

Create `taskmaster.json`:

```json
{
  "programs": {
    "worker": {
      "command": "/usr/local/bin/worker",
      "args": ["--queue", "default"],
      "directory": "/var/lib/worker",
      "environment": {
        "LOG_LEVEL": "info"
      },
      "autostart": true
    }
  }
}
```

`command` is required. `args`, `directory`, and `environment` are optional.
Programs marked `autostart` are launched when the daemon starts.

## Run

Build the daemon and control shell:

```sh
go build -o taskmasterd ./cmd/taskmasterd
go build -o taskmasterctl ./cmd/taskmasterctl
```

Start the daemon using the default config and socket paths:

```sh
./taskmasterd
```

The daemon defaults to `taskmaster.json` and `taskmaster.sock` in the current
directory. Both paths can be changed with `-config` and `-socket`.

Use the control shell (the socket path must match the daemon's):

```sh
./taskmasterctl list
./taskmasterctl status worker
./taskmasterctl start worker
./taskmasterctl stop worker
./taskmasterctl restart worker
```

The control shell also accepts `-socket path` before the command.
