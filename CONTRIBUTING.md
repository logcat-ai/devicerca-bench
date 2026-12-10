# Contributing to DeviceRCA-Bench

Contributions are welcome as pull requests. Every commit carries a Developer Certificate of
Origin sign-off (https://developercertificate.org), which states that you wrote the change or
otherwise have the right to submit it under this repository's licences:

    Signed-off-by: Your Name <you@example.com>

`git commit -s` adds the line. A pull request with an unsigned commit is not merged.

Code contributions are licensed under the Apache License, Version 2.0; documentation and
specification text under CC BY 4.0 (see NOTICE).

Before opening a pull request, run:

    go vet ./...
    go test ./...

The packages here depend on the Go standard library only, and a change that adds a module
dependency is not merged.
