package main

import (
	"fmt"
	"math"
)

type Point struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type Geofence struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Polygon []Point `json:"polygon"`
	Radius  float64 `json:"radius,omitempty"`
}

// Ray-casting algorithm to determine if a point is inside a polygon
// https://www.youtube.com/watch?v=RSXM9bgqxJM
func isPointInPolygon(point Point, polygon []Point) bool {
	n := len(polygon)
	inside := false

	j := n - 1
	for i := 0; i < n; i++ {
		if ((polygon[i].Lng > point.Lng) != (polygon[j].Lng > point.Lng)) &&
			(point.Lat < (polygon[j].Lat-polygon[i].Lat)*(point.Lng-polygon[i].Lng)/(polygon[j].Lng-polygon[i].Lng)+polygon[i].Lat) {
			inside = !inside
		}
		j = i
	}
	return inside
}

func isPointInCircle(point Point, center Point, radius float64) bool {
	d := haversineDistance(point, center)
	return d <= radius
}

// Computing the great circle Distance between two points using the Haversine formula
// https://www.movable-type.co.uk/scripts/latlong.html
func haversineDistance(p1, p2 Point) float64 {
	// Radius of the Earth in meters
	const R = 6371000
	lat1, lat2 := p1.Lat*math.Pi/180, p2.Lat*math.Pi/180
	dLat := (p2.Lat - p1.Lat) * math.Pi / 180
	dLng := (p2.Lng - p1.Lng) * math.Pi / 180

	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

func CheckGeofence(point Point, geofence Geofence) bool {
	if geofence.Radius > 0 && len(geofence.Polygon) > 0 {
		return isPointInCircle(point, geofence.Polygon[0], geofence.Radius)
	}
	if len(geofence.Polygon) > 0 {
		return isPointInPolygon(point, geofence.Polygon)
	}
	return false
}

func main() {
	polygon := []Point{
		{Lat: 6.5244, Lng: 3.3792},
		{Lat: 6.5250, Lng: 3.3800},
		{Lat: 6.5238, Lng: 3.3810},
		{Lat: 6.5230, Lng: 3.3795},
	}

	geofence := Geofence{
		ID:      "1",
		Name:    "Lagos Zone",
		Polygon: polygon,
	}

	testPoint := Point{Lat: 6.5244, Lng: 3.3800}

	if CheckGeofence(testPoint, geofence) {
		fmt.Println("Point is inside the geofence")
	} else {
		fmt.Println("Point is outside the geofence")
	}

}
