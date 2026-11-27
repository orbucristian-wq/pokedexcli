

package main

import "testing"


func TestCleanInput(t *testing.T) {

	cases := []struct{
	input string
	expected []string
	}{


	{
		input: "hello world",
		expected : []string {"hello","world"},


	},


	{
		input: "hello friend",
		expected : []string{"hello","friend"},

	},



}

	for _ , c := range  cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("Not the same len")
			continue

		}


		for i := range actual {
			cuvant := actual[i]
			cuvantE := c.expected[i]


			if cuvant != cuvantE {
				t.Errorf("Cuvintele nu sunt la fel ")
				continue
			}


		}



	}
}
