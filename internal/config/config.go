package config

import "path"

var Debug bool
var MetadataDBPath = path.Join("/data", "lettuce-sync-cloud.db")
var PostgresDBUrL = "postgres://lettucesync:lettucesync@ls-cloud-db:5432/lettucesync?sslmode=disable"
