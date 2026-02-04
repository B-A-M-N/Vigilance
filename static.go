package vigilance

import "embed"

//go:embed frontend/dist/*
var StaticAssets embed.FS
