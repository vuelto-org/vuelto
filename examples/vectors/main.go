package main

import (
	"log"

	exampleicon "vuelto.pp.ua/examples/internal/exampleicon"
	vuelto "vuelto.pp.ua/pkg"
)

func main() {
	w, err := vuelto.NewWindow("Vectors Example - Vuelto", 800, 600, true, false)
	if err != nil {
		log.Fatal(err)
	}
	w.SetIcon(exampleicon.Image())

	r := w.NewRenderer2D()
	vector2A := vuelto.NewVector2D(0.2, 0.1)
	vector2B := vuelto.NewVector2D(0.05, 0.05)
	vector2Sum := vuelto.AddVector2D(*vector2A, *vector2B)
	vector2Difference := vuelto.SubtractVector2D(*vector2A, *vector2B)

	vector3A := vuelto.NewVector3D(1, 2, 3)
	vector3B := vuelto.NewVector3D(3, 2, 1)
	vector3Sum := vuelto.AddVector3D(*vector3A, *vector3B)
	vector3Difference := vuelto.SubtractVector3D(*vector3A, *vector3B)

	_ = vector2Sum
	_ = vector2Difference
	_ = vector3Sum
	_ = vector3Difference

	for !w.Close() {
		r.ClearColor([4]int{35, 40, 55, 255})
		if err := r.DrawRect(vector2Sum.X, vector2Sum.Y, 0.2, 0.2, [4]int{80, 180, 220, 255}); err != nil {
			log.Fatal(err)
		}
		if err := r.DrawRect(vector2Difference.X, vector2Difference.Y, 0.15, 0.15, [4]int{220, 120, 80, 255}); err != nil {
			log.Fatal(err)
		}
		w.Refresh()
	}
}
