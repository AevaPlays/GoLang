package sprint

type Circle struct {
	Radius    float32
	Diameter  float32
	Area      float32
	Perimeter float32
}

func GetCircle(r float32) Circle {

	pi := float32(3.14)
	D := 2 * r
	A := pi * (r * 2)
	P := 2 * pi * r

	return Circle{

		Radius:    r,
		Diameter:  D,
		Area:      A,
		Perimeter: P,
	}
}
