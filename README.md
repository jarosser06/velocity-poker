# Velocity Poker CLI

A CLI tool for managing the Velocity Poker game; a competitive scoring system that uses AI augmentation tools to encourage aggressive bidding and team capability building.

## Features

- **Game Initialization**: Set up new games with configurable scope levels and block durations
- **Round Management**: Start, close, and track game rounds with full lifecycle management  
- **Scoring System**: Calculate points using the formula `(T-shirt Size)² × (Scope Multiplier) ÷ (Blocks Bid)`
- **Bonus Tracking**: Award points for automation development (25 pts for autonomous, 10 pts for human-in-loop)
- **Leaderboards**: Current round and overall game standings with detailed statistics
- **Player Analytics**: Individual player performance tracking and velocity charts
- **JSON Storage**: All data stored in JSON format for Git-friendly version control

## Installation

```bash
# Build from source
make build

# Install to $GOPATH/bin
make install

# Or run directly
go run ./cmd/vp <command>
```

## Quick Start

```bash
# Initialize a new game (defaults to task scope, 4-hour blocks, current directory)
./bin/vp init

# Start a round
./bin/vp round start

# Score a task for a player
./bin/vp score @alice --blocks-bid 2 --blocks-actual 2 --size M

# Award a bonus
./bin/vp score @bob --bonus autonomous_automation

# View leaderboard
./bin/vp leaderboard

# View player statistics
./bin/vp stats player @alice

# View team velocity progression
./bin/vp stats velocity

# Close the round
./bin/vp round close

# Use custom database directory via environment variable
VELOCITY_POKER_DB=/path/to/game/data ./bin/vp leaderboard
```

## Available Commands

### Game Management
- `vp init` - Initialize new game with scope level and block duration
- `vp rules set/show/history` - Manage game configuration

### Round Management  
- `vp round start/close/status/stats/list` - Full round lifecycle management

### Scoring
- `vp score @username --blocks-bid N --blocks-actual N --size S/M/L/XL/XXL` - Score tasks
- `vp score @username --bonus autonomous_automation|human_in_loop` - Award bonuses

### Reporting
- `vp leaderboard` - Current and overall standings
- `vp stats player @username` - Individual player analytics
- `vp stats velocity` - Team velocity progression

### Configuration
- `--database` flag or `VELOCITY_POKER_DB` environment variable - Specify database directory

## Game Rules

### Scoring Formula
**Points = (T-shirt Size)² × (Scope Multiplier) ÷ (Blocks Bid)**

### T-shirt Sizes
- S = 1 point base
- M = 2 point base  
- L = 3 point base
- XL = 4 point base
- XXL = 5 point base

### Scope Multipliers
- Task = 1x multiplier
- Story = 2x multiplier
- Epic = 4x multiplier

### Bonus Points
- Autonomous automation: 25 points
- Human-in-loop automation: 10 points

### Penalty System
- **Hit/beat bid**: Full points awarded
- **Miss bid**: (T-shirt Size) points minus 1 point per block missed (minimum 0)

## Development

```bash
# Run tests
make test

# Run with coverage
make coverage

# Lint code  
make lint

# Full development cycle
make dev

# Show all available commands
make help
```

## Architecture

- **Domain Layer**: Core business logic and types (`internal/domain/`)
- **Storage Layer**: JSON file management (`internal/storage/`) 
- **Commands**: CLI command implementations (`internal/commands/`)
- **CLI Framework**: HashiCorp CLI for command routing (`cmd/vp/`)

## Storage Format

All game data is stored as JSON files in the current working directory:

```
./
├── config.json         # Game configuration
├── game.log            # Configuration change history  
└── rounds/
    ├── 2024-01-15.json # Completed rounds
    └── current.json    # Active round (if any)
```

## Testing

Full test coverage with:
- Unit tests for domain logic and scoring calculations
- Integration tests for storage operations  
- Table-driven tests for edge cases
- Race condition testing

## License

Built according to the Velocity Poker game specification with JSON storage and go-critic linting.