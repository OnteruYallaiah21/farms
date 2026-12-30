package animals

import "fmt"

func animalNoPrefix(species string) string {
	if species == "CATTLE" {
		return "CT"
	}
	return "BF"
}

func FormatAnimalNo(species string, seq int) string {
	if seq < 1 {
		seq = 1
	}
	return fmt.Sprintf("%s-%03d", animalNoPrefix(species), seq)
}
