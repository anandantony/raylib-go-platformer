package app

import (
	"platformer/src/constants"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type MusicManager struct {
	Current *rl.Music
}

type App struct {
	currentScene constants.Scenes
	musicManager MusicManager
}

var bgColor = rl.NewColor(0, 55, 55, 255)
var textColor = rl.NewColor(255, 255, 255, 255)

func (app *App) Init() {
	app.currentScene = constants.MainMenu

	// Initialize window
	width := rl.GetScreenWidth()
	height := rl.GetScreenHeight()
	rl.InitWindow(int32(width), int32(height), "Platformer")
	rl.SetWindowState(rl.FlagFullscreenMode)
	rl.SetTargetFPS(60)

	// Initialize audio
	rl.InitAudioDevice()

	bgmWav := rl.LoadMusicStream("assets/audio/music/bgm.wav")
	app.musicManager.Current = &bgmWav
	rl.PlayMusicStream(bgmWav)
	rl.SetMusicVolume(bgmWav, 0.5)
}

func (app *App) Cleanup() {
	if app.musicManager.Current != nil {
		rl.StopMusicStream(*app.musicManager.Current)
		rl.UnloadMusicStream(*app.musicManager.Current)
	}
	rl.CloseAudioDevice()
	rl.CloseWindow()
}

func (app *App) Update() {
	for !rl.WindowShouldClose() {
		rl.UpdateMusicStream(*app.musicManager.Current)
		rl.BeginDrawing()

		rl.ClearBackground(bgColor)
		rl.DrawText("Congrats! You created your first window!", 190, 200, 20, textColor)

		// Get timePlayed scaled to bar dimensions (400 pixels)
		timePlayed := rl.GetMusicTimePlayed(*app.musicManager.Current) / rl.GetMusicTimeLength(*app.musicManager.Current) * 100 * 4

		rl.DrawText("MUSIC SHOULD BE PLAYING!", 255, 250, 20, rl.LightGray)

		rl.DrawRectangle(200, 270, 400, 12, rl.LightGray)
		rl.DrawRectangle(200, 270, int32(timePlayed), 12, rl.Maroon)
		rl.DrawRectangleLines(200, 270, 400, 12, rl.Gray)

		rl.EndDrawing()
	}
}
