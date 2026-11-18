package lang

import (
	"strings"
	"testing"
)

func TestIsEnglish(t *testing.T) {
	cases := []struct {
		name string
		text string
		want bool
	}{
		{"english job", "We are looking for a senior backend engineer to join our payments team. You will design APIs, run Postgres at scale and mentor two engineers. You have five years of experience with Go and a strong sense of ownership for the reliability of the systems you build.", true},
		{"english resume bullets", "Led the migration of 12 services from Python to Go with zero downtime. Cut p95 latency by 40% by redesigning the caching layer for the payments API. Mentored four engineers and ran the on-call rotation for the platform team across two years.", true},
		{"german", "Wir suchen einen erfahrenen Backend-Entwickler für unser Zahlungsteam. Du entwirfst APIs, betreibst Postgres im großen Maßstab und betreust zwei Entwickler. Du hast fünf Jahre Erfahrung mit Go und übernimmst Verantwortung für die Zuverlässigkeit unserer Systeme.", false},
		{"spanish", "Buscamos un ingeniero de backend senior para unirse a nuestro equipo de pagos. Diseñarás APIs, gestionarás Postgres a gran escala y serás mentor de dos ingenieros. Tienes cinco años de experiencia con Go y un fuerte sentido de responsabilidad por la fiabilidad.", false},
		{"french", "Nous recherchons un ingénieur backend senior pour rejoindre notre équipe paiements. Vous concevrez des API, exploiterez Postgres à grande échelle et accompagnerez deux ingénieurs. Vous avez cinq ans d'expérience avec Go et le sens des responsabilités.", false},
		{"japanese", strings.Repeat("私たちは決済チームに参加するシニアバックエンドエンジニアを探しています。", 4), false},
		{"short", "Staff Engineer", true},
	}
	for _, c := range cases {
		if got := IsEnglish(c.text); got != c.want {
			t.Errorf("%s: IsEnglish = %v, want %v", c.name, got, c.want)
		}
	}
}
