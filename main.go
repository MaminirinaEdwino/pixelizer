package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg" // Enregistre le décodeur JPEG
	"image/png"    // Enregistre le décodeur/encodeur PNG
	"os"
)

var PaletteGameBoy = color.Palette{
	color.RGBA{R: 0x0f, G: 0x38, B: 0x0f, A: 0xff}, // Vert très foncé
	color.RGBA{R: 0x30, G: 0x62, B: 0x30, A: 0xff}, // Vert foncé
	color.RGBA{R: 0x8b, G: 0xac, B: 0x0f, A: 0xff}, // Vert clair
	color.RGBA{R: 0x9b, G: 0xbc, B: 0x0f, A: 0xff}, // Vert très clair
}

// Palette Pico-8 (Une palette rétro moderne de 16 couleurs très populaire)
var PalettePico8 = color.Palette{
	color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff}, // Noir
	color.RGBA{R: 0x1d, G: 0x2b, B: 0x53, A: 0xff}, // Bleu nuit
	color.RGBA{R: 0x7e, G: 0x25, B: 0x53, A: 0xff}, // Bordeaux
	color.RGBA{R: 0x00, G: 0x87, B: 0x51, A: 0xff}, // Vert foncé
	color.RGBA{R: 0xab, G: 0x52, B: 0x36, A: 0xff}, // Marron
	color.RGBA{R: 0x5f, G: 0x57, B: 0x4f, A: 0xff}, // Gris foncé
	color.RGBA{R: 0xc2, G: 0xc3, B: 0xc7, A: 0xff}, // Gris clair
	color.RGBA{R: 0xff, G: 0xf1, B: 0xe8, A: 0xff}, // Blanc cassé
	color.RGBA{R: 0xff, G: 0x00, B: 0x4d, A: 0xff}, // Rouge
	color.RGBA{R: 0xff, G: 0xa3, B: 0x00, A: 0xff}, // Orange
	color.RGBA{R: 0xff, G: 0xec, B: 0x27, A: 0xff}, // Jaune
	color.RGBA{R: 0x00, G: 0xe4, B: 0x36, A: 0xff}, // Vert vif
	color.RGBA{R: 0x29, G: 0xad, B: 0xff, A: 0xff}, // Bleu ciel
	color.RGBA{R: 0x83, G: 0x76, B: 0x9c, A: 0xff}, // Lavande
	color.RGBA{R: 0xff, G: 0x77, B: 0xa8, A: 0xff}, // Rose
	color.RGBA{R: 0xff, G: 0xcc, B: 0xaa, A: 0xff}, // Chair
}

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

func Convert(filePath string, palette int, pixeLevel int) {
	file, err := os.Open(filePath)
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
	pixelatedImg := Pixelate(img, pixeLevel)

	// 3. Appliquer la quantification de couleur (Optionnel mais recommandé)
	bounds := pixelatedImg.Bounds()
	finalImg := image.NewRGBA(bounds)

	activePalette := PalettePico8
	switch palette {
	case 1:
		activePalette = PalettePico8
	case 2:
		activePalette = PaletteGameBoy
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			originalColor := pixelatedImg.At(x, y)
			// On limite à 4 nuances par canal (soit 4x4x4 = 64 couleurs possibles au total)
			// retroColor := QuantizeColor(originalColor, 4)
			retroColor := activePalette.Convert(originalColor)
			finalImg.Set(x, y, retroColor)
		}
	}

	// 4. Sauvegarder le résultat
	stats, _ := file.Stat()
	outFile, err := os.Create("pixelize_" + stats.Name())
	if err != nil {
		fmt.Println("Erreur création fichier:", err)
		return
	}
	defer outFile.Close()

	png.Encode(outFile, finalImg)
	fmt.Println("Pixel art généré avec succès dans 'output_pixelart.png' !")
}

func main() {
	convert := flag.Bool("convert", false, "option to convert an image into pixel art")
	filePath := flag.String("filename", "original", "Path of the image to convert")
	colorPalette := flag.Int("palette", 1, "The color palette that you want to apply")
	pixelLevel := flag.Int("pixel", 8, "The pixel level for the image")
	flag.Parse()
	switch {
	case *convert:
		Convert(*filePath, *colorPalette, *pixelLevel)
	default:
		fmt.Println("Pixelizer")
		fmt.Println("A little CLI tool that allow you to convert your image into pixel art")
		fmt.Println()
		fmt.Println("Usage")
		fmt.Println("pixelizer --convert --filename IMG-20250718-WA0074_decoupe.png --pixel 2 --palette 2")
		fmt.Println()
		fmt.Println("Option : ")
		fmt.Println("\t--convert:\t to specify that you want to convert an image")
		fmt.Println("\t--filename:\t to specify the filename/filepath")
		fmt.Println("\t--pixel:\t for the size of pixel block in the pixel image, by default it's 8")
		fmt.Println("\t--palette:\t for choosing another color palette for the pixel image")
	}
}
