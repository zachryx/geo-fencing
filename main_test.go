package main

import (
	"testing"
)

func TestIsPointInPolygon(t *testing.T) {
	polygon := []Point{
		{Lat: 6.5244, Lng: 3.3792},
		{Lat: 6.5250, Lng: 3.3800},
		{Lat: 6.5238, Lng: 3.3810},
		{Lat: 6.5230, Lng: 3.3795},
	}

	tests := []struct {
		name     string
		point    Point
		expected bool
	}{
		{"Point inside polygon", Point{Lat: 6.5244, Lng: 3.3800}, true},
		{"Point outside polygon", Point{Lat: 6.5300, Lng: 3.3900}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isPointInPolygon(tt.point, polygon)
			if result != tt.expected {
				t.Errorf("isPointInPolygon(%v, polygon) = %v, want %v", tt.point, result, tt.expected)
			}
		})
	}
}

func TestIsPointInCircle(t *testing.T) {
	center := Point{Lat: 6.5244, Lng: 3.3792}

	tests := []struct {
		name     string
		point    Point
		radius   float64
		expected bool
	}{
		{"Point inside circle", Point{Lat: 6.5244, Lng: 3.3792}, 1000, true},
		{"Point on circle edge", Point{Lat: 6.5244, Lng: 3.3792}, 0, true},
		{"Point outside circle", Point{Lat: 6.5300, Lng: 3.3900}, 100, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isPointInCircle(tt.point, center, tt.radius)
			if result != tt.expected {
				t.Errorf("isPointInCircle(%v, %v, %f) = %v, want %v", tt.point, center, tt.radius, result, tt.expected)
			}
		})
	}
}

func TestCheckGeofence(t *testing.T) {
	polygon := []Point{
		{Lat: 6.5244, Lng: 3.3792},
		{Lat: 6.5250, Lng: 3.3800},
		{Lat: 6.5238, Lng: 3.3810},
		{Lat: 6.5230, Lng: 3.3795},
	}

	polygonGeofence := Geofence{
		ID:      "1",
		Name:    "Lagos Zone",
		Polygon: polygon,
	}

	circleGeofence := Geofence{
		ID:      "2",
		Name:    "Lagos Circle",
		Polygon: []Point{{Lat: 6.5244, Lng: 3.3792}},
		Radius:  1000,
	}

	tests := []struct {
		name     string
		point    Point
		geofence Geofence
		expected bool
	}{
		{"Point inside polygon geofence", Point{Lat: 6.5244, Lng: 3.3800}, polygonGeofence, true},
		{"Point outside polygon geofence", Point{Lat: 6.5300, Lng: 3.3900}, polygonGeofence, false},
		{"Point inside circle geofence", Point{Lat: 6.5244, Lng: 3.3792}, circleGeofence, true},
		{"Point outside circle geofence", Point{Lat: 6.5300, Lng: 3.3900}, circleGeofence, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckGeofence(tt.point, tt.geofence)
			if result != tt.expected {
				t.Errorf("CheckGeofence(%v, %s) = %v, want %v", tt.point, tt.geofence.Name, result, tt.expected)
			}
		})
	}
}
