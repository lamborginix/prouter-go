# prouter-go

Prompt request router for small AI side projects. Prefix rules come from an
ini-style file, the longest match wins, and the decision is printed or appended
to a log file.

    go run . serve --rules routes.ini --log decisions.log

Validate rules without serving anything:

    go run . check --rules routes.ini

Exit codes: 0 ok, 1 bad rules or io error, 2 usage error.

Source: https://github.com/lamborginix/prouter-go
