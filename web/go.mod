// This nested module prevents Go's ./... pattern from traversing npm packages
// that may include unrelated Go source files.
module learnloop/web

go 1.26
