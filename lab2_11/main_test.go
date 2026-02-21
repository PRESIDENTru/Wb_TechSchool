package main

import (
	"reflect"
	"testing"
)

const (
	success = "\u2713"
	failed  = "\u2717"
)

func TestAnagrams(t *testing.T) {
	t.Log("Given the need to test Anagrams's behavior at different input data.")
	{
		testID := 0
		t.Logf("\tTest %d:\tWhen given empty slice", testID)
		{
			slice := []string{}
			res := Anagrams(slice)
			ok := len(res) == 0
			trueRes := make(map[string][]string, len(slice))
			if !ok {
				t.Fatalf("\t%s\tShould be: %T.", failed, trueRes)
			}
			t.Logf("\t%s\tShould be able", success)
		}
		testID++
		t.Logf("\tTest %d:\tWhen given true slice", testID)
		{
			slice := []string{"пятак", "пятка", "тяпка", "листок", "стол", "слиток", "столик"}
			res := Anagrams(slice)
			trueRes := map[string][]string{
				"листок": {"листок", "слиток", "столик"},
				"пятак":  {"пятак", "пятка", "тяпка"},
			}
			ok := reflect.DeepEqual(res, trueRes)
			if !ok {
				t.Fatalf("\t%s\tShould be: %T.", failed, trueRes)
			}
			t.Logf("\t%s\tShould be able", success)
		}
		testID++
		t.Logf("\tTest %d:\tWhen no anagrams exist", testID)
		{
			slice := []string{"кот", "дом", "лес"}
			res := Anagrams(slice)

			ok := len(res) == 0
			if !ok {
				t.Fatalf("\t%s\tExpected empty result, got: %#v", failed, res)
			}
			t.Logf("\t%s\tShould be able", success)
		}
		testID++
		t.Logf("\tTest %d:\tWhen all words are anagrams", testID)
		{
			slice := []string{"abc", "bca", "cab"}
			res := Anagrams(slice)

			ok := len(res) == 1
			if !ok {
				t.Fatalf("\t%s\tExpected 1 group, got: %#v", failed, res)
			}
			t.Logf("\t%s\tShould be able", success)
		}
		testID++
		t.Logf("\tTest %d:\tWhen words have different cases", testID)
		{
			slice := []string{"Пятак", "пЯткА", "ТЯПКА"}
			res := Anagrams(slice)

			ok := len(res) == 1
			if !ok {
				t.Fatalf("\t%s\tExpected 1 group, got: %#v", failed, res)
			}
			t.Logf("\t%s\tShould be able", success)
		}
	}
}
