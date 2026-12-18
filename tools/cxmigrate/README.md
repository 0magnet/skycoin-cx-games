# cxmigrate

Rewrites CX source written for the 2021 compiler so it compiles with the
current one, and lists what it cannot fix.

```
go run ./tools/cxmigrate -o out/ path/to/old-game
go run ./tools/cxmigrate -w -check /path/to/cx path/to/old-game
```

`-o dir` writes the result under `dir`, `-w` rewrites in place, and with
neither it only reports. `-check cx` runs `cx --ast --enable=graphics` on
the result and prints the compile errors left (`-enable` changes the
libraries).

What it rewrites:

- old imports (`gl`, `glfw`, `gltext`, `al`, `os`, `time`) to `sys/...`,
  and adds the `sys/` import of a built-in package a file uses without one
- `str.*` functions to the `string.*` names, and `==`, `!=` and `+` on
  strings to `string.EqualityByByteValue` and `string.Concatenation`
  where an operand is a string literal or a variable, parameter, function
  or field declared `str`
- the `global` statement at the top of every function, including
  `global pkg.Name` for the globals of an imported package
- types the old compiler found in an imported package without naming it
  become `pkg.Type`
- non-breaking spaces in the source

What it reports as `manual:` and leaves alone:

- locals that shadow a global, function, type or package
- a package named like a built-in one (`time`)
- the old glfw API (quoted window and callback names, four argument
  `CreateWindow`), `gl.Strs`, `gl.Free`, `gl.Destroy`
- `gltext` (not in the browser build) and `os.Getwd`
- functions that return a struct, and `goto` to a label in another function

Types are only known from declarations, so a comparison of two struct
fields of type `str` is not found. Run with `-check` to see what the
compiler still rejects.
