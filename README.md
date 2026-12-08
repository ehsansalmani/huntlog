# huntlog

![Banner](assets/banner.jpg)

**A simple and clean CLI time tracker designed for Bug Bounty hunters and Pentesters.**

Track how much time you spend on each target/project directly from your terminal.

---

## Features

- Start and stop work sessions on projects
- Track total hours spent per project
- Mark projects as completed
- View active session status
- Generate a clean summary report
- Lightweight (pure Go, no external dependencies)
- Data stored locally in `~/.huntlog/data.json`

---

## Installation

```bash
# Clone the repository
git clone https://github.com/YOUR-USERNAME/huntlog.git
cd huntlog

# Build
go build -o huntlog

# Optional: Move to PATH
sudo mv huntlog /usr/local/bin/
```

Or run directly:

```bash
go run main.go start my-target
```

---

## Usage

```bash
# Start working on a project
huntlog start target-name

# Stop the current session
huntlog stop

# Check current active session
huntlog status

# List all projects with total time
huntlog list

# Mark a project as completed
huntlog complete target-name

# Show summary report
huntlog report
```

### Example Workflow

```bash
huntlog start shop.example.com
# ... do your recon / testing ...
huntlog stop

huntlog start shop.example.com
# ... continue later ...
huntlog stop

huntlog list
huntlog complete shop.example.com
huntlog report
```

---

## Data Storage

All data is stored in:

```
~/.huntlog/data.json
```

You can backup or edit this file manually if needed.

---

## Why huntlog?

Most time trackers are either too complex or not designed for security testing workflows.  
`huntlog` is made specifically for people who jump between multiple targets and want a fast, terminal-native way to log their time.

---

## License

MIT License

---

## Author

Built for the bug bounty & pentest community.
