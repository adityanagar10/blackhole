package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	screenWidth           = int32(800)
	screenHeight          = int32(600)
	rayVelocity           = float32(300)
	rayPosition           = float32(0)
	raySeperation         = float32(40)
	rayLength             = float32(100)
	speedOfLight          = float32(299792458)
	gravitationalConstant = float32(6.67e-11)
	blackHoleMass         = float32(1.989e30)
	renderRadius          = float32(0)
)

func DrawRays() {
	blackHoleX := float32(screenWidth) / 2
	blackHoleY := float32(screenHeight) / 2

	for i := float32(0); i <= float32(screenHeight); i = i + raySeperation {
		rayHead := rl.Vector2{X: rayPosition, Y: i}
		rayTail := rl.Vector2{X: 0, Y: i}

		// Check if ray intersects with black hole
		// Calculate intersection point with circle
		dx := rayHead.X - rayTail.X  // X cooridate of head at given time
		dy := rayHead.Y - rayTail.Y  // Y cooridate of head at given time
		fx := rayTail.X - blackHoleX // X cooridate of head w.r.t center of blackhole
		fy := rayTail.Y - blackHoleY // Y cooridate of head w.r.t center of blackhole

		a := dx*dx + dy*dy
		b := 2 * (fx*dx + fy*dy)
		c := (fx*fx + fy*fy) - renderRadius*renderRadius

		discriminant := b*b - 4*a*c

		if discriminant >= 0 && a != 0 {
			// Ray intersects circle, find intersection point
			t := (-b - float32(math.Sqrt(float64(discriminant)))) / (2 * a)
			if t >= 0 && t <= 1 {
				// Intersection within ray segment
				intersectX := rayTail.X + t*dx
				intersectY := rayTail.Y + t*dy
				intersectPoint := rl.Vector2{X: intersectX, Y: intersectY}
				rl.DrawLineEx(rayTail, intersectPoint, 3, rl.White)
			} else {
				// No valid intersection, draw full ray
				rl.DrawLineEx(rayTail, rayHead, 3, rl.White)
			}
		} else {
			// No intersection, draw full ray
			rl.DrawLineEx(rayTail, rayHead, 3, rl.White)
		}
	}
}

func DrawBlackHole() {
	// Calculate and set renderRadius if not already set
	if renderRadius == 0 {
		schwarzschildRadius := (2 * gravitationalConstant * blackHoleMass) / (speedOfLight * speedOfLight)
		renderRadius = schwarzschildRadius * 1e12 // Scale up for visibility
		if renderRadius < 10 {
			renderRadius = 10 // Minimum visible size
		}
		if renderRadius > 50 {
			renderRadius = 50 // Maximum size
		}
	}

	// Draw black hole at center of screen
	center := rl.Vector2{X: float32(screenWidth) / 2, Y: float32(screenHeight) / 2}
	rl.DrawCircleV(center, renderRadius, rl.DarkGray)
	rl.DrawCircleLinesV(center, renderRadius, rl.White)
}

func main() {
	rl.InitWindow(screenWidth, screenHeight, "Clear Ray Movement")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	for !rl.WindowShouldClose() {
		deltaTime := rl.GetFrameTime()

		displacement := rayVelocity * deltaTime
		rayPosition += displacement

		// Reset when hit the edge
		if rayPosition > float32(screenWidth)+rayLength {
			rayPosition = float32(0)
		}

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		DrawBlackHole()
		DrawRays()

		// Show the physics values
		rl.DrawText("Speed (velocity): 300 px/sec", 10, 10, 20, rl.White)

		rl.EndDrawing()
	}
}
