# prouter-go

Prompt request router for small AI side projects. A prompt is matched against
prefix rules from an ini-style file, the longest prefix wins, and the chosen
handler plus the decision is printed (or appended to a log).

    go run . serve --rules routes.ini --log decisions.log

Rules look like this:

    sum       = summarizer
    sum:long  = deep_summary
    code      = codegen

Anything that matches nothing goes to the `fallback` handler.

Source: https://github.com/lamborginix/prouter-go
