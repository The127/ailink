// The server says when a list changed. A few things change without anyone saying so, like
// an AI whose session is gone or a request that nobody answered in time. That is why the
// lists are also loaded again after this many milliseconds.
export const loadAgainAfter = 60_000
