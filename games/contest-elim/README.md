# Contest Elim

A command line game. Contestants each choose a number, then dice are rolled
until only one contestant is left. The winner is the last one whose number
has not been rolled. Type `done` when everyone has chosen.

Original author: corpusc (README of skycoin/cx-games), with commits by
galah4d and Zerin Tursic. Original code:
https://github.com/skycoin/cx-games/tree/main/contest-elim

What changed in this port:

- imports, `str.*` functions and string comparisons use the current names
  (`sys/string`, `string.PrintLine`, `string.EqualityByByteValue`)
- every function declares the globals it uses with a `global` statement
- the source moved from `cmd/main.cx` to `main.cx`

The port was made with `tools/cxmigrate`. The game logic is unchanged.

Run it with `cx --enable=file,clock,random main.cx`, or in the browser
playground, where the input box answers the prompts.
