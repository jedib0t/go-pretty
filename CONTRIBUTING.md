# Contributing to go-pretty

Thanks for wanting to help. This project is maintained by one person in their
spare time, so please read this before you open a pull request.

## Open an issue first

Open an issue and wait for a maintainer to agree to the change before you send a
pull request. You can skip this for typos and documentation fixes.

In the issue, say:

- what you were using go-pretty for when you ran into the problem
- the smallest piece of code that shows it
- what you got, and what you expected instead

For security problems, see [SECURITY.md](SECURITY.md).

## What is likely to be accepted

- fixes for problems that you or your users have run into
- features that were agreed to in an issue
- corrections to the documentation

## What is likely to be closed

- pull requests without an agreed issue
- fixes for cases found only by scanning the code, that nobody has hit in real use
- speedups without a real use case that needs them
- refactoring, renaming or extra tests that nobody asked for

These may be closed without a detailed review. It is not a judgment of you or
your work; every change has to be reviewed and then maintained for years.

## Pull requests

- Keep to one change per pull request, and one open pull request at a time.
- Fill in the template: a short description of the issue and the fix, and the
  output before and after.
- Add a test that fails without your change.
- Run `make test` and `make test-race`. `make tools` installs the tools they need.
- Keep the code working with the Go version in [go.mod](go.mod).
- Do not break the public API. That includes adding methods to the `Writer`
  interfaces; new rendering options go into the structs under `Style()`.

Pull requests are reviewed in batches, about once a month. There is no need to
ask for a review in the meantime.

## Using AI tools

You can use them, but you are responsible for what you send. Make sure that you
have run the code, that you understand the change, and that you can answer
questions about it yourself. Keep descriptions and replies short, and in your own
words.
