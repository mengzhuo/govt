# awesome-go submission notes

Current rules are in
[awesome-go CONTRIBUTING.md](https://github.com/avelino/awesome-go/blob/master/CONTRIBUTING.md).
Go Report Card has been sunset and is not part of the requirements.

## Entry

Category: **Command Line → Advanced Console UIs**

Position alphabetically after `goscaf` and before `huh` in the Advanced Console UIs category:

~~~md
- [govt](https://github.com/mengzhuo/govt) - Pure Go VT terminal emulator core with parser, screen model, and scrollback.
~~~

Description is neutral, concise, and ends with a period.

## PR body

~~~md
Forge link: https://github.com/mengzhuo/govt
pkg.go.dev: https://pkg.go.dev/github.com/mengzhuo/govt
Coverage: https://app.codecov.io/gh/mengzhuo/govt
~~~

## Checklist

- [x] Open source license (MIT)
- [x] `go.mod`
- [x] English README and Go doc comments
- [x] Tests with coverage >= 80% for non-data packages
- [x] CI configured
- [x] Package is in a category with at least 3 entries
- [x] At least 5 months of repository history
- [x] At least one SemVer release tag (`vX.Y.Z`)

Published releases include `v0.5.1`, `v0.5.2` and `v0.5.3`. The Release
workflow creates the GitHub release for each tag.

~~~sh
git tag -a v0.5.3 -m "govt v0.5.3"
git push origin v0.5.3
~~~
