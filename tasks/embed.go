// Package tasks holds the practice tasks: one folder for each exam, and in it
// exam.yaml and one folder for each task.
package tasks

import "embed"

// FS has every exam folder.
//
//go:embed */*
var FS embed.FS
