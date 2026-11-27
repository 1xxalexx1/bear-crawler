package main

import "testing"

func TestIsBear(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		// so true
		{"Polar mammal", "The polar bear is a mammal", true},
		{"Hunting seals", "Polar bears hunt seals on sea ice", true},
		{"YELLING", "POLAR BEARS ARE ENDANGERED.", true},
		{"diggin", "Bears use their claws to dig for roots.", true},
		{"BIG", "A grizzly bear can weigh over 300 kilograms.", true},
		{"salamon", "Grizzlies fish for salmon in the river.", true},
		{"nepotism", "Bear cubs stay with their mother for two years.", true},
		{"lazy ahh", "The cub, a few months old, slept.", true},          // im realising cub could also mean wolf cub. whatever
		{"honey, honeeeeey", "Brown bears eat honey and berries.", true}, // UNNhhh reference
		{"Beardam Beardra", "Black bears climb trees.", true},
		{"shleep", "Bears spend the winter in hibernation.", true},

		// LYING
		{"SPORT!", "The Chicago Bears won on Sunday.", false},
		{"Stocks!!", "Investors fear a bear market.", false},
		{"anti-bear language", "Please bear with me.", false},
		{"cartoons", "The Care Bears are a cartoon.", false},
		{"bridge!", "The bridge can bear heavy loads.", false},
		{"noisy!!", "She could not bear the noise.", false},
		{"emty :(", "", false},

		// sneaky bears also lie
		{"street", "The street was quiet and the bear market fell.", false},
		{"bears need space", "The office cubicle was small and I bear it.", false},
		{"bears need new (?)", "The furniture was old and I could not bear it.", false},
		{"fur going further", "Further reading on the bear market is below.", false},

		// decisions decisions
		{"hibernation pt2", "Bears hibernate through the winter.", true},
		{"no idea how to fix that so", "The Chicago Bears wear black and orange.", false},
		{"i added animal to the list", "Bears are large animals.", true},
		{"scaring bears", "Hikers carry bells to scare bears away from the forest.", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := isAboutBear(tc.in)
			if got != tc.want {
				t.Errorf("isBear(%v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}
