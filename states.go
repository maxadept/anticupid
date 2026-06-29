package main

// GameState represents the current state of the game
type GameState int

const (
	StateIntro GameState = iota
	StateMenu
	StatePlaying
	StateSettings
	StateGameOver
	StateLevelSelect
	StateLevelComplete
	StateVictory
)
