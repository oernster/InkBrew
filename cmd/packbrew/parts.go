package main

import (
	"context"

	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/ui/canvas"

	"inkbrew/internal/infrastructure/packed"
	"inkbrew/internal/infrastructure/sources"
)

// articles holds every sentence of Wikipedia to its article's revision (FR-011).
func (p packer) articles(ctx context.Context) (string, error) {
	of, _ := sources.Passages(p.all)
	return p.Articles(ctx, of)
}

// reading is how the other pages are read.
var reading = shared.Reading{}

// pages holds every sentence of any other page to it (FR-011).
func (p packer) pages(ctx context.Context) (string, error) {
	_, of := sources.Passages(p.all)
	return p.Pages(ctx, of, reading)
}

// photographs makes the two pictures of each and takes away those of nothing (FR-020).
func (p packer) photographs(ctx context.Context) (string, error) {
	return p.Photographs(ctx, canvas.Whole, packed.Photographs, shared.Shots(sources.Shots(p.all)))
}

// writeCredits writes who made what (FR-003).
func (p packer) writeCredits(context.Context) (string, error) {
	return p.WriteCredits(sources.Credits(p.all))
}
