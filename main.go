package main

import (
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg" // Enregistre le décodeur JPEG
	"image/png"    // Enregistre le décodeur/encodeur PNG
	"os"
)

// Pixelate prend une image d'origine et la taille des blocs de pixels (ex: 8, 16)
func Pixelate(img image.Image, blockSize int) image.Image {
	bounds := img.Bounds()
	// On crée une nouvelle image RGBA aux mêmes dimensions
	result := image.NewRGBA(bounds)

	// On parcourt l'image par blocs
	for y := bounds.Min.Y; y < bounds.Max.Y; y += blockSize {
		for x := bounds.Min.X; x < bounds.Max.X; x += blockSize {

			// Option simple : on prend la couleur du pixel en haut à gauche du bloc
			c := img.At(x, y)

			// On remplit le bloc de taille blockSize x blockSize avec cette couleur
			for dy := range blockSize {
				for dx := range blockSize {
					currX := x + dx
					currY := y + dy

					// On vérifie qu'on ne dépasse pas les bordures de l'image
					if currX < bounds.Max.X && currY < bounds.Max.Y {
						result.Set(currX, currY, c)
					}
				}
			}
		}
	}
	return result
}

func QuantizeColor(c color.Color, levels int) color.RGBA64 {
	r, g, b, a := c.RGBA() // Valeurs de 0 à 65535

	// Fonction de quantification sur 16 bits
	quantize := func(val uint32) uint16 {
		if levels <= 1 {
			return 0
		}
		// Ramener à une échelle de [0, levels-1], arrondir, puis replacer sur [0, 65535]
		scaled := float64(val) / 65535.0
		quantized := uint16(float64(int(scaled*float64(levels-1))) / float64(levels-1) * 65535)
		return quantized
	}

	return color.RGBA64{
		R: quantize(r),
		G: quantize(g),
		B: quantize(b),
		A: uint16(a),
	}
}

func main() {
	// 1. Ouvrir l'image source
	file, err := os.Open("input3.jpg")
	if err != nil {
		fmt.Println("Erreur ouverture:", err)
		return
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		fmt.Println("Erreur décodage:", err)
		return
	}

	// 2. Appliquer la pixelisation (blocs de 8 pixels)
	pixelatedImg := Pixelate(img, 16)

	// 3. Appliquer la quantification de couleur (Optionnel mais recommandé)
	bounds := pixelatedImg.Bounds()
	finalImg := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			originalColor := pixelatedImg.At(x, y)
			// On limite à 4 nuances par canal (soit 4x4x4 = 64 couleurs possibles au total)
			retroColor := QuantizeColor(originalColor, 4)
			finalImg.Set(x, y, retroColor)
		}
	}

	// 4. Sauvegarder le résultat
	outFile, err := os.Create("output_pixelart.png")
	if err != nil {
		fmt.Println("Erreur création fichier:", err)
		return
	}
	defer outFile.Close()

	png.Encode(outFile, finalImg)
	fmt.Println("Pixel art généré avec succès dans 'output_pixelart.png' !")
}
