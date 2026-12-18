# Skycoin CX Games

Games written in [CX](https://github.com/skycoin/skycoin-cx), the Skycoin
programming language, ported to the current compiler so that they also run in
the [browser playground](https://github.com/skycoin/skycoin-cx-playground).

Each game is a folder under `games/` with its source, assets, a README that
credits the original author and links the original code, and an entry in
`games_test.go`.

| Game | Description | Original author |
| ---- | ----------- | --------------- |
| [contest-elim](games/contest-elim) | Dice elimination contest, in the terminal | corpusc |
| [gem-vault](games/gem-vault) | A maze chase with drones and three mazes, built on the Pacman engine | galah4d (engine) |

The old sources are in [skycoin/cx-games](https://github.com/skycoin/cx-games)
(2021). `tools/cxmigrate` rewrites old CX source to the current language and
lists what it cannot fix, and `tools/mazegen` writes the mazes of gem-vault.
`scripts/playground-sync.sh` copies the games into a playground checkout.

## Tests

`CX=/path/to/cx go test ./...` compiles every game and runs the terminal
ones. Without `CX` the tests are skipped. Graphical games are also run in
headless Brave by the playground's `browsertest`.

## License

To be decided. The original cx-games repository has no license file.
