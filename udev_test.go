package main

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

const (
	udevRulesPath  = "udev/70-sensordeck.rules"
	groupRulesPath = "udev/71-sensordeck-group.rules"
)

// TestTheUdevRuleHoldsTheHidrawRulesAndTheUsbfsRule checks the lines whole, so that a rule loosened by an edit
// fails here and not on a user's machine.
func TestTheUdevRuleHoldsTheHidrawRulesAndTheUsbfsRule(test *testing.T) {
	content, err := os.ReadFile(udevRulesPath)
	if err != nil {
		test.Fatal(err)
	}
	lines := strings.Split(string(content), "\n")
	wanted := []string{
		`SUBSYSTEM=="hidraw", ATTRS{idVendor}=="0483", ATTRS{idProduct}=="0065", MODE="0660", TAG+="uaccess"`,
		`SUBSYSTEM=="hidraw", ATTRS{idVendor}=="1b1c", ATTRS{idProduct}=="0c2a", MODE="0660", TAG+="uaccess"`,
		`SUBSYSTEM=="usb", ENV{DEVTYPE}=="usb_device", ATTR{idVendor}=="0483", ATTR{idProduct}=="0065", MODE="0660", TAG+="uaccess"`,
	}
	for _, wantedLine := range wanted {
		if !containsLine(lines, wantedLine) {
			test.Errorf("%s has no line %q", udevRulesPath, wantedLine)
		}
	}
	for _, line := range lines {
		for _, forbidden := range []string{"power/control", "power/autosuspend_delay_ms"} {
			if strings.Contains(line, forbidden) {
				test.Errorf("%s holds a line that sets %s: %q", udevRulesPath, forbidden, line)
			}
		}
	}
}

// TestTheGroupRuleFileHoldsExactlyTheThreeGroupRules checks the rules whole and in full, so that a loosened or added
// rule fails here and not on a user's machine.
func TestTheGroupRuleFileHoldsExactlyTheThreeGroupRules(test *testing.T) {
	content, err := os.ReadFile(groupRulesPath)
	if err != nil {
		test.Fatal(err)
	}
	var rules []string
	for _, line := range strings.Split(string(content), "\n") {
		for _, forbidden := range []string{"uaccess", "0666", "power/control", "power/autosuspend_delay_ms"} {
			if strings.Contains(line, forbidden) {
				test.Errorf("%s holds a line with %s: %q", groupRulesPath, forbidden, line)
			}
		}
		if line != "" && !strings.HasPrefix(line, "#") {
			rules = append(rules, line)
		}
	}
	wanted := []string{
		`SUBSYSTEM=="hidraw", ATTRS{idVendor}=="0483", ATTRS{idProduct}=="0065", GROUP="sensordeck", MODE="0660"`,
		`SUBSYSTEM=="hidraw", ATTRS{idVendor}=="1b1c", ATTRS{idProduct}=="0c2a", GROUP="sensordeck", MODE="0660"`,
		`SUBSYSTEM=="usb", ENV{DEVTYPE}=="usb_device", ATTR{idVendor}=="0483", ATTR{idProduct}=="0065", GROUP="sensordeck", MODE="0660"`,
	}
	if !reflect.DeepEqual(rules, wanted) {
		test.Errorf("%s holds the rules %q, want %q", groupRulesPath, rules, wanted)
	}
}

func containsLine(lines []string, wanted string) bool {
	for _, line := range lines {
		if line == wanted {
			return true
		}
	}
	return false
}
