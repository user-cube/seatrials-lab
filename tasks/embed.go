// Package tasks holds the practice tasks, one folder for each.
package tasks

import "embed"

// FS has every task folder.
//
//go:embed */*
var FS embed.FS
