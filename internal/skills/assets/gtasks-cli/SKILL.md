---
name: gtasks-cli
description: Manage Google Tasks from the command line - view, create, update, delete tasks and task lists. Use when the user asks to interact with Google Tasks, manage to-do items, create task lists, mark tasks complete, or check their Google Tasks.
homepage: https://github.com/BRO3886/gtasks
license: MIT
compatibility: Requires gtasks CLI tool to be installed and authenticated
metadata:
  author: BRO3886
  version: "1.0"
required-env:
  - name: GTASKS_CLIENT_ID
    description: Google OAuth2 client ID — can also be set in config file under [credentials]
  - name: GTASKS_CLIENT_SECRET
    description: Google OAuth2 client secret — can also be set in config file under [credentials]
allowed-tools: Bash(gtasks:*)
---

# Google Tasks CLI Skill

This skill enables you to manage Google Tasks directly from the command line using the `gtasks` CLI tool.

It can also be installed into supported AI agent skill directories with the built-in `gtasks skills` commands.

## Prerequisites

Before using any commands, ensure the following requirements are met:

### 1. GTasks Installation

Check if gtasks is installed on the system:

```bash
# Cross-platform check (works on macOS, Linux, Windows Git Bash)
gtasks --version 2>/dev/null || gtasks.exe --version 2>/dev/null || echo "gtasks not found"

# Or use which/where commands
# macOS/Linux:
which gtasks

# Windows (Command Prompt):
where gtasks

# Windows (PowerShell):
Get-Command gtasks
```

**If gtasks is not installed:**

**Homebrew (recommended on macOS/Linux):**
```bash
brew tap BRO3886/tap
brew install gtasks
```

**macOS/Linux (install script):**
```bash
curl -fsSL https://gtasks.sidv.dev/install | bash
```
Installs to `~/.local/bin` by default. Set `INSTALL_DIR` to override:
```bash
INSTALL_DIR=/usr/local/bin curl -fsSL https://gtasks.sidv.dev/install | bash
```

**Manual install:**
1. Download the binary for your system from [GitHub Releases](https://github.com/BRO3886/gtasks/releases)
2. Move to a directory in your PATH (e.g. `~/.local/bin` or `/usr/local/bin`)
3. `chmod +x gtasks`

**Windows:** Download the binary from [GitHub Releases](https://github.com/BRO3886/gtasks/releases) and add to PATH.

Verify installation: `gtasks --version`

**IMPORTANT for Agents:** Always check if gtasks is installed before attempting to use it. If the command is not found, inform the user and provide installation instructions.

### 2. Environment Variables

Set up Google OAuth2 credentials as environment variables:

```bash
export GTASKS_CLIENT_ID="your-client-id.apps.googleusercontent.com"
export GTASKS_CLIENT_SECRET="your-client-secret"
```

**How to get credentials:**
1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Create a new project or select an existing one
3. Enable the Google Tasks API
4. Create OAuth2 credentials (Application type: "Desktop app")
5. Note the authorized redirect URIs that gtasks uses:
   - `http://localhost:8080/callback`
   - `http://localhost:8081/callback`
   - `http://localhost:8082/callback`
   - `http://localhost:9090/callback`
   - `http://localhost:9091/callback`

**For persistent setup**, the recommended approach is to add credentials to the gtasks config file:

```toml
# ~/.config/gtasks/config.toml  (new installs)
# ~/.gtasks/config.toml          (legacy installs)
[credentials]
client_id     = "your-client-id.apps.googleusercontent.com"
client_secret = "your-client-secret"
```

Set permissions: `chmod 600 ~/.config/gtasks/config.toml`

Alternatively, export from your shell profile — do not commit these values to version control:

```bash
export GTASKS_CLIENT_ID="your-client-id"
export GTASKS_CLIENT_SECRET="your-client-secret"
```

### 3. Authentication

Once environment variables are set, authenticate with Google:

```bash
gtasks login
```

This will open a browser for OAuth2 authentication. The token is stored in the system keyring (macOS Keychain, Linux Secret Service, Windows Credential Manager). On headless systems where no keyring is available, it falls back to a token file in the config directory. If you no longer need access, run `gtasks logout` to remove the stored token.

### 4. Optional: Install This Skill for Supported Agents

If `gtasks` is already installed, you can install this skill into supported agent directories with:

```bash
gtasks skills install
```

Supported agent targets:

- `claude` -> `~/.claude/skills/gtasks-cli/`
- `codex` -> `~/.agents/skills/gtasks-cli/`
- `openclaw` -> `~/.openclaw/skills/gtasks-cli/`

Useful commands:

```bash
gtasks skills status
gtasks skills install --agent codex
gtasks skills install --agent all
gtasks skills uninstall --agent codex
```

For automated setups, prefer `--agent <name>` or `--agent all` to avoid interactive prompts.

## Core Concepts

- **Task Lists**: Containers that hold tasks (like "Work", "Personal", "Shopping")
- **Tasks**: Individual to-do items within a task list
- **Task Properties**: Title (required), notes/description (optional), due date (optional), status (pending/completed)

## Command Structure

All commands follow this pattern:
```
gtasks [command] [subcommand] [flags] [arguments]
```

## Authentication

### Login
```bash
gtasks login
```
Opens browser for Google OAuth2 authentication. Required before using any other commands.

### Logout
```bash
gtasks logout
```
Removes stored credentials from the system keyring (and token file if present).

## Skill Management

These commands manage installation of the `gtasks-cli` skill itself for supported AI agents.

### Check Skill Status

```bash
gtasks skills status
```

Shows whether the skill is installed for Claude, Codex, and OpenClaw, along with the installed version when available.

### Install the Skill

```bash
gtasks skills install
gtasks skills install --agent claude
gtasks skills install --agent codex
gtasks skills install --agent openclaw
gtasks skills install --agent all
```

Installs the embedded `gtasks-cli` skill files into the selected agent skill directory.

### Uninstall the Skill

```bash
gtasks skills uninstall
gtasks skills uninstall --agent codex
gtasks skills uninstall --agent all
```

Removes the installed `gtasks-cli` skill from the selected agent skill directory.

## Task List Management

### View All Task Lists
```bash
gtasks tasklists view
```
Displays all task lists with numbered indices.

**Output Example:**
```
[1] My Tasks
[2] Work
[3] Personal
```

### Create a Task List
```bash
gtasks tasklists add -t "Work Projects"
gtasks tasklists add --title "Shopping List"
```
Creates a new task list with the specified title.

**Flags:**
- `-t, --title`: Task list title (required)

### Delete a Task List
```bash
gtasks tasklists rm
```
Interactive prompt to select and delete a task list.

### Update Task List Title
```bash
gtasks tasklists update -t "New Title"
```
Interactive prompt to select a task list and update its title.

**Flags:**
- `-t, --title`: New title for the task list (required)

## Task Management

All task commands can optionally specify a task list using the `-l` flag. If omitted, gtasks uses `GTASKS_DEFAULT_TASKLIST` env var or `tasks.default_task_list` from the config file. If only one list exists, it is selected automatically. Otherwise you'll be prompted interactively.

### View Tasks

**Basic view:**
```bash
gtasks tasks view
gtasks tasks view -l "Work"
```

**Include completed tasks:**
```bash
gtasks tasks view --include-completed
gtasks tasks view -i
```

**Show only completed tasks:**
```bash
gtasks tasks view --completed
```

**Sort tasks:**
```bash
gtasks tasks view --sort=due        # Sort by due date
gtasks tasks view --sort=title      # Sort by title
gtasks tasks view --sort=position   # Sort by position (default)
```

**Output formats:**
```bash
gtasks tasks view --format=table    # Table format (default)
gtasks tasks view --format=json     # JSON output
gtasks tasks view --format=csv      # CSV output
```

**Limit results:**
```bash
gtasks tasks view --max 10          # Show at most 10 tasks (0 = all)
```

**Table Output Example:**
```
Tasks in Work:
No  Title              Description         Status     Due
1   Finish report      Q4 analysis         pending    25 December 2024
2   Team meeting       Weekly sync         pending    -
3   Code review        PR #123            completed  20 December 2024
```

**JSON Output Example:**
```json
[
  {
    "id": "MTIzNDU2Nzg5",
    "number": 1,
    "title": "Finish report",
    "description": "Q4 analysis",
    "status": "pending",
    "due": "2024-12-25"
  }
]
```

### Create a Task

**Interactive mode:**
```bash
gtasks tasks add
gtasks tasks add -l "Work"
```
Prompts for title, notes, and due date.

**Flag mode:**
```bash
gtasks tasks add -t "Buy groceries"
gtasks tasks add -t "Finish report" -n "Q4 analysis" -d "2024-12-25"
gtasks tasks add -t "Call dentist" -d "tomorrow"
gtasks tasks add -t "Team meeting" -d "Dec 25"
```

**Recurring tasks:**
```bash
gtasks tasks add -t "Standup" -d "2025-02-10" --repeat daily --repeat-count 5
gtasks tasks add -t "Weekly sync" -d "2025-02-10" --repeat weekly --repeat-until "2025-03-10"
```

**Flags:**
- `-t, --title`: Task title (required for non-interactive mode)
- `-n, --note`: Task notes/description (optional)
- `-d, --due`: Due date (optional, flexible format)
- `-r, --repeat`: Repeat pattern: `daily`, `weekly`, `monthly`, `yearly`
- `--repeat-count`: Number of occurrences for repeating task
- `--repeat-until`: End date for repeating task (e.g., `2025-03-01`)

**Date Format Examples:**
The date parser supports many formats:
- `2024-12-25` (ISO format)
- `Dec 25, 2024`
- `December 25`
- `tomorrow`
- `next Friday`
- `12/25/2024`

See [dateparse examples](https://github.com/araddon/dateparse#extended-example) for all supported formats.

### Update a Task

**Flag mode (non-interactive):**
```bash
gtasks tasks update 1 -l "Work" --title "New title"
gtasks tasks update 1 -l "Work" --note "Updated note" --due "tomorrow"
gtasks tasks update -l "Work" --id "<task-id>" --title "New title"
```

**Interactive mode:**
```bash
gtasks tasks update 1 -l "Work"
gtasks tasks update -l "Work" --id "<task-id>"
```

**Flags:**
- `--id`: Exact Google Tasks ID (mutually exclusive with task number)
- `-t, --title`: New title
- `-n, --note`: New notes/description
- `-d, --due`: New due date

### Mark Task as Complete

**With task number or stable ID:**
```bash
gtasks tasks done 1
gtasks tasks done 3 -l "Work"
gtasks tasks done -l "Work" --id "<task-id>"
```

**Interactive mode:**
```bash
gtasks tasks done
gtasks tasks done -l "Personal"
```
Prompts to select a task from the list.

### Undo a Completed Task

Marks a completed task as incomplete again:

```bash
gtasks tasks undo 1 -l "Work"
gtasks tasks undo -l "Work" --id "<task-id>"
gtasks tasks undo -l "Work"         # Interactive selection
```

### Clear Completed Tasks

Hides all completed tasks in a list from API responses:

```bash
gtasks tasks clear -l "Work" --force   # Skip confirmation (-f)
gtasks tasks clear -l "Work"           # Prompts for confirmation
```

### Delete a Task

**With task number or stable ID:**
```bash
gtasks tasks rm 2
gtasks tasks rm 1 -l "Shopping"
gtasks tasks rm -l "Shopping" --id "<task-id>"
```

**Interactive mode:**
```bash
gtasks tasks rm
gtasks tasks rm -l "Work"
```
Prompts to select a task to delete.

### View Task Details

**With task number or stable ID:**
```bash
gtasks tasks info 1
gtasks tasks info 3 -l "Work"
gtasks tasks info 3 -l "Work" -i    # Include completed tasks when indexing by number
gtasks tasks info -l "Work" --id "<task-id>"
```

**Interactive mode:**
```bash
gtasks tasks info
gtasks tasks info -l "Personal"
```

**Output Example:**
```
Task: Finish report
ID: MTIzNDU2Nzg5
Status: Needs action
Due: 25 December 2024
Notes: Complete Q4 analysis and submit to manager

Links:
  - https://docs.google.com/document/d/...

View in Google Tasks: https://tasks.google.com/...
```

## Common Workflows

### Quick Task Creation
When a user says "add a task to my work list":
```bash
gtasks tasks add -l "Work" -t "Task title"
```

### Check Today's Tasks
```bash
gtasks tasks view --sort=due
```

### Complete Multiple Tasks
```bash
gtasks tasks done -l "Work"
# Interactive prompt appears, select task
gtasks tasks done -l "Work"
# Repeat as needed
```

### View All Tasks Across Lists
Run view command multiple times for each list, or first list all task lists:
```bash
gtasks tasklists view
gtasks tasks view -l "Work"
gtasks tasks view -l "Personal"
```

### Export Tasks
```bash
gtasks tasks view --format=json > tasks.json
gtasks tasks view --format=csv > tasks.csv
```

## Best Practices

1. **Always check authentication first**: If commands fail with authentication errors, run `gtasks login`

2. **Use task list flag for automation**: When scripting or when the user specifies a list name, use `-l` flag to avoid interactive prompts

3. **Leverage flexible date parsing**: The `--due` flag accepts natural language dates like "tomorrow", "next week", etc.

4. **Use appropriate output format**:
   - Table format for human-readable output
   - JSON for parsing/integration with other tools
   - CSV for spreadsheet import

5. **Prefer `--id` in scripts and automation**: Task numbers are ephemeral and shift when tasks are added, completed, or deleted. Capture the stable `id` from `gtasks tasks view --format=json` (or `tasks info` / `tasks add`) and pass `--id "<task-id>"` to `update`, `done`, `undo`, `rm`, or `info`. `--id` and a positional number are mutually exclusive.

6. **Handle missing lists gracefully**: If a user specifies a non-existent list name, the command will error. Always verify list names first with `gtasks tasklists view`.

## Error Handling

Common errors and solutions:

- **"Failed to get service"** or **Authentication errors**:
  - First, ensure environment variables are set: `echo $GTASKS_CLIENT_ID`
  - If variables are not set, export them (see Prerequisites section)
  - Then run `gtasks login` to authenticate
- **"incorrect task-list name"**: The specified list name doesn't exist. Use `gtasks tasklists view` to see available lists
- **"Incorrect task number"**: The task number is invalid. Use `gtasks tasks view` to see current task numbers
- **"Date format incorrect"**: The date string couldn't be parsed. Use formats like "2024-12-25", "tomorrow", or "Dec 25"

## Examples

### Example 1: Create a shopping list and add items
```bash
gtasks tasklists add -t "Shopping"
gtasks tasks add -l "Shopping" -t "Milk"
gtasks tasks add -l "Shopping" -t "Bread"
gtasks tasks add -l "Shopping" -t "Eggs"
```

### Example 2: Review and complete work tasks
```bash
gtasks tasks view -l "Work" --sort=due
gtasks tasks done 1 -l "Work"
```

### Example 3: Add task with deadline
```bash
gtasks tasks add -l "Work" -t "Submit proposal" -n "Include budget and timeline" -d "next Friday"
```

### Example 4: Export completed tasks
```bash
gtasks tasks view --completed --format=json -l "Work" > completed_work.json
```

## Tips for Agents

### Before Running Any Commands

1. **Check gtasks installation first**:
   ```bash
   # Try to run gtasks version check
   gtasks --version 2>/dev/null || gtasks.exe --version 2>/dev/null
   ```
   If this fails, inform the user that gtasks is not installed and provide installation instructions from the Prerequisites section.

2. **Verify environment variables are set**:
   ```bash
   # Check if variables exist (macOS/Linux)
   [ -n "$GTASKS_CLIENT_ID" ] && echo "GTASKS_CLIENT_ID is set" || echo "GTASKS_CLIENT_ID is not set"
   [ -n "$GTASKS_CLIENT_SECRET" ] && echo "GTASKS_CLIENT_SECRET is set" || echo "GTASKS_CLIENT_SECRET is not set"

   # Windows PowerShell
   if ($env:GTASKS_CLIENT_ID) { "GTASKS_CLIENT_ID is set" } else { "GTASKS_CLIENT_ID is not set" }
   if ($env:GTASKS_CLIENT_SECRET) { "GTASKS_CLIENT_SECRET is set" } else { "GTASKS_CLIENT_SECRET is not set" }
   ```

3. **Check authentication status**:
   ```bash
   gtasks tasklists view &>/dev/null && echo "Authenticated" || echo "Not authenticated - run 'gtasks login'"
   ```

### General Tips

- When the user mentions "tasks" without specifying a tool, ask if they want to use Google Tasks
- If the user asks about their tasks, first run `gtasks tasklists view` to see available lists
- Always confirm which task list to use if not specified by the user
- When creating tasks with dates, prefer explicit date formats (YYYY-MM-DD) over relative terms for clarity
- Remember that task numbers are 1-indexed and change after modifications
- If a command requires interaction but you're running non-interactively, use flags to provide all required information
