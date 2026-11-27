package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/KeatonSu/knight-odyssey-go/internal/app"
	"github.com/KeatonSu/knight-odyssey-go/internal/game"
)

func main() {
	ebiten.SetWindowSize(game.ScreenWidth*2, game.ScreenHeight*2)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("Pixel Knight Odyssey")
	ebiten.SetTPS(game.TPS)

	application := app.New()
	if err := ebiten.RunGame(application); err != nil {
		log.Fatalf("knight-odyssey exited with error: %v", err)
	}
}
