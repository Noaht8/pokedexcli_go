# pokedexcli_go

<div align="center">

# ⚡ Pokedex CLI

**Explore the Pokémon world and catch 'em all, right from your terminal.**

![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![PokeAPI](https://img.shields.io/badge/Data-PokeAPI-EF5350?style=for-the-badge)
![CLI](https://img.shields.io/badge/Interface-CLI-2E3440?style=for-the-badge&logo=gnubash&logoColor=white)

</div>

---

## 🚀 Quick start

```bash
git clone https://github.com/Noaht8/pokedexcli_go.git
cd pokedexcli_go
go run .
```

## 🎮 Commands

| Command | What it does |
|---|---|
| `map` / `mapb` | Next / previous 20 location areas |
| `explore <area>` | List the Pokémon in an area |
| `catch <pokemon>` | Throw a Pokéball |
| `inspect <pokemon>` | Show stats of a caught Pokémon |
| `pokedex` | List everything you've caught |
| `help` / `exit` | Show help / quit |

## 🕹️ Demo

```text
Pokedex > explore pastoria-city-area
Exploring pastoria-city-area...
Found Pokemon:
 - tentacool
 - ...

Pokedex > catch pidgey
Throwing a Pokeball at pidgey...
pidgey was caught!
```

## 🧠 Under the hood

- **Cached requests:** repeat lookups skip the network, and old entries are cleared automatically.
- **Fair odds:** the higher a Pokémon's base experience, the harder it is to catch.
- **Tested:** run `go test ./...`

```text
.
├── internal/pokeapi/   # API client and types
├── pokecache/          # thread-safe expiring cache
├── command_*.go        # one file per command
└── repl.go             # input loop
```

## 🗺️ Roadmap

- [ ] Save the Pokedex between sessions
- [ ] Command history with the ↑ key
- [ ] Ball types
- [ ] Party, battles and evolution
