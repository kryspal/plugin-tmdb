# plugin-tmdb

Metadata for movies, series, people and collections from The Movie Database. An official [Kryspal Media](https://github.com/kryspal) plugin, built on [plugin-sdk](https://github.com/kryspal/plugin-sdk).

```sh
go build -o tmdb .
go vet ./... && go test ./...
```

## Automatic matching

A name search marks its first candidate as confirmed (`SearchCandidate.confirmed`) when the plugin is sure: the score is 0.9 or more (the title matched, and the year, the shape of the series and the other features did not take it down) and the candidate is at least 0.1 ahead of the second one. Two works that fit equally well are never confirmed, a sequel query never confirms the first film, and the `limit` of the request does not hide the second candidate from the decision. A server that applies a single confirmed candidate on its own does so; everything else stays a suggestion in the identify dialog, ordered by the score, which is always the plugin's honest estimate. A server that does not know the field looks at the scores and decides the same way.

Implementation notes: [docs/design.md](docs/design.md).

Licensed under the Apache License 2.0 (see `LICENSE` and `NOTICE`).

Official builds are signed and published through the Kryspal plugin catalog; builds from source are treated as third-party plugins.
