# Library and response contracts

This release includes the independently usable GetPlayedItems and GetAncestors
methods and the metadata/webhook fields already required by library consumers.

JSON-returning requests reject empty/whitespace bodies. QueryResult decoding
requires a result object. Items remains optional and nullable as documented by
Jellyfin, including unaired series with no episodes. Null or omitted Items and
an empty Items array remain valid within the result object.
DELETE requests without a response value continue to support 204.

Tests cover malformed responses and valid empty pages through httptest.Server.

Reference: https://typescript-sdk.jellyfin.org/interfaces/generated-client.BaseItemDtoQueryResult.html
