package main

import (
	"testing"

	"github.com/egoist/mygo/ui/shader"
)

func TestShadersAndAudioCompile(t *testing.T) {
	if _, err := shader.Compile(skyShaderSrc); err != nil {
		t.Fatalf("sky.kage compile failed: %v", err)
	}
	if _, err := shader.Compile(particleShaderSrc); err != nil {
		t.Fatalf("particle.kage compile failed: %v", err)
	}
	if snd := synthAssembleSound(); snd == nil {
		t.Fatal("synthAssembleSound returned nil")
	}
	if snd := synthMusicBoxNote(392.0, 196.0); snd == nil {
		t.Fatal("synthMusicBoxNote returned nil")
	}
}
