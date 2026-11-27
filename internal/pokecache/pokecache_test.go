package pokecache

import (
	"testing"
	"time"
)

func TestPokeCache(t *testing.T) {
	cache := NewCache(5 * time.Second)

	cache.Add("pikachu", []byte("electric"))

	val1, val2 := cache.Get("pikachu")
	if val2 != true {
		t.Errorf("Test picat")

	}

	x := string(val1)

	if x != "electric" {
		t.Errorf("Test picat nu este aceelasi cuvant")
	}

}


func TestPokeCacheFresh(t *testing.T) {
	interval := time.Millisecond * 100
	cache := NewCache(interval)

	cache.Add("pikachu", []byte("electric"))

	x := "pikachu"
	sirByte , bool := cache.Get(x)
	if bool != true {
		t.Errorf("Eroare ")
	}



	if "electric" != string(sirByte) {
		t.Errorf("Eroare byte")
	}




}



func TestPokeExpiration(t *testing.T) {
	x := "pikachu"

	cache := NewCache(100 * time.Millisecond)
	cache.Add(x, []byte("electric"))

	time.Sleep(300 * time.Millisecond)

	val1 , val2 := cache.Get(x)

	if val2 == true {
		t.Errorf("Eroare timing")
	}

	if val1 != nil  {
		t.Errorf("Eroare corectitudine == ")
	}






}













