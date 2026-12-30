# AGENTS.md

Guidance for AI coding agents working in this repository.

## Naming

Names follow the naming standard of skycoin-cx,
[docs/NamingStandard.md](https://github.com/skycoin/skycoin-cx/blob/main/docs/NamingStandard.md),
which gives the source behind each rule. In short:

- A name is a Java type style noun phrase (UpperCamelCase) that reads from the
  general to the specific, so related names share a prefix and sort together:
  `AgentChatUserRequestText`, `AgentChatUserRequestQueue`.
- A verb is the last word: `AgentChatUserRequestQueueAdd`,
  `AgentChatUserRequestQueueRemove`.
- Words are whole words, so `Identifier` and not `ID`. The only abbreviations
  are usual acronyms such as `JSON`, `URL`, `CX`, `LLM` and `HTTP`, and the
  object model words of skycoin-cx: `Def` (the object struct), `Gid` (its
  generational index) and `Mgn` (its manager).
- These words say nothing and are not used: `Data`, `Info`, `Item`, `Value`,
  `Thing`, `Object`, `Stuff`, `Misc`, `Manager`, `Handler`, `Helper`, `Util`,
  `Process`, `Do`, `Tmp`, `Temp` and `Message`, nor a bare `Tool`, `Name` or
  `Result`.
- Booleans take no `is` or `has` prefix.
- A str that carries meaning is a one-field struct named by these rules,
  because CX accepts no `type X str`.
- Nothing that leaves the process is renamed: JSON keys, program arguments,
  file formats and the tool names the model API sees.

`make check-names` fails on a Go name that breaks these rules and is not in
`naming-rule-exceptions.txt`, which only shrinks.

A Go file is named in two or more lower-case words joined by hyphens, subject
first, after what it declares, such as `run-replay-check.go`. Go's `_test`,
GOOS and GOARCH suffixes and the `_unix` and `_other` build-tag suffixes stay
after the name. `make check-file-names` fails on any other Go file name outside
the CX agent folders, unless `go-file-name-allowlist.txt` lists it. That list
only shrinks.

## Writing

Name the program. Never write "the agent" or "the tool" when a reader cannot
tell which one is meant. Write cx-agent, femtoclaw, zclaw, the agent server or
the name of the person.

- The first sentence names its subject. Do not open with "it" or "this" for
  something in an earlier message.
- Write "the X" only after X has a name or an explanation in the same text.
- Explain a term before you use it, or in the same sentence.
- One word means one thing. CX is the language, cx is the program that
  compiles and runs CX source files, and CX OS is the desktop in the browser.
- Every verb has its object, and every actor has a name. Look the name of a
  function up in the source.
- A number says what was measured, on which computer, and compared with what.
- A list holds things of one kind.
- Say where a thing is. A file has a path, a pull request has a repository and
  a number.
- These rules hold for messages, reports, pull requests, comments and documents.

File tools behave like their POSIX counterparts. They do nothing the caller did
not ask for, such as making a missing directory.
