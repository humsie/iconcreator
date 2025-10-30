package iconcreator

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"os"

	"github.com/gabriel-vasile/mimetype"
	"github.com/nfnt/resize"
	"golang.org/x/image/webp"
)

//go:embed static
var staticFiles embed.FS

type IconCreator struct {
	Icon *image.RGBA

	baseImg image.Image
	maskImg image.Image

	canvasWidth  int
	canvasHeight int
	targetWidth  int
	targetHeight int
}

func (i *IconCreator) SetupCanvas() (err error) {

	i.baseImg, err = i.LoadStaticFile("folder.png")
	if err != nil {
		return fmt.Errorf("Error loading folder.png: %w", err)
	}

	i.canvasWidth = i.baseImg.Bounds().Size().X
	i.canvasHeight = i.baseImg.Bounds().Size().Y

	i.maskImg, err = i.LoadStaticFile("folder-mask.png")
	if err != nil {
		return fmt.Errorf("Error loading folder-mask.png: %w", err)
	}

	i.targetWidth = i.maskImg.Bounds().Size().X
	i.targetHeight = i.maskImg.Bounds().Size().Y

	i.Icon = image.NewRGBA(image.Rect(0, 0, i.canvasWidth, i.canvasHeight))

	draw.Draw(i.Icon, i.baseImg.Bounds(), i.baseImg, image.Pt(0, 0), draw.Src)

	return nil
}

type DrawMethod string

const (
	DRAWMETHOD_COVER   = "cover"   // 	Resize the background image to cover the entire container, even if it has to stretch the image or cut a little bit off one of the edges
	DRAWMETHOD_FILL    = "fill"    //
	DRAWMETHOD_CONTAIN = "contain" //Resize the background image to make sure the image is fully visible
)

func (i *IconCreator) DrawMasked(imgPath string, method DrawMethod) (image.Image, error) {

	var rW, rH float64 // ratioWidth, ratioHeight

	/** Copy base image **/
	icon := image.NewRGBA(i.Icon.Rect)
	icon.Pix = append([]uint8{}, i.Icon.Pix...)

	/** Load image **/
	imgData, err := i.LoadFile(imgPath)
	if err != nil {
		return nil, err
	}

	/** Calculate dimensions **/
	width := imgData.Bounds().Dx()
	height := imgData.Bounds().Dy()

	rW = float64(i.targetWidth) / float64(width)
	rH = float64(i.targetHeight) / float64(height)

	rMax := math.Max(rW, rH)
	rMin := math.Min(rW, rH)
	var scaleX, scaleY float64

	switch method {
	case DRAWMETHOD_COVER:
		scaleX = rMax
		scaleY = rMax
		break
	case DRAWMETHOD_FILL:
		scaleX = rW
		scaleY = rH
		break
	case DRAWMETHOD_CONTAIN:
		scaleX = rMin
		scaleY = rMin
		break
	}

	_ = rMax
	_ = rMin

	newWidth := int(float64(width) * scaleX)
	newHeight := int(float64(height) * scaleY)
	offsetX := 39  //int((canvasWidth - newWidth) / 2)
	offsetY := 258 //int((canvasHeight - newHeight) / 2)

	imgDataResized := resize.Resize(uint(newWidth), uint(newHeight), imgData, resize.NearestNeighbor)

	draw.DrawMask(
		icon,
		image.Rect(offsetX, offsetY, offsetX+i.targetWidth, offsetY+i.targetHeight),
		imgDataResized,
		image.Pt(
			(newWidth-i.targetWidth)/2,
			(newHeight-i.targetHeight)/2,
		),
		i.maskImg,
		image.Pt(0, 0),
		draw.Over,
	)

	return icon, nil
}

func (i *IconCreator) LoadStaticFile(path string) (image.Image, error) {

	var imageData image.Image

	content, err := staticFiles.ReadFile("static/" + path)
	if err != nil {
		return nil, err
	}

	mime, err := mimetype.DetectReader(bytes.NewReader(content))

	switch mime.String() {
	case "image/jpeg":
		imageData, err = jpeg.Decode(bytes.NewReader(content))
	case "image/png":
		imageData, err = png.Decode(bytes.NewReader(content))
	default:
		return nil, errors.New("unknown image filetype: " + mime.String())
	}
	return imageData, nil
}

func (i *IconCreator) LoadFile(path string) (image.Image, error) {

	var imageData image.Image

	imageInfo, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if imageInfo.IsDir() {
		return nil, errors.New("file cant be a directory")
	}

	mime, err := mimetype.DetectFile(path)

	fp, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fp.Close()

	switch mime.String() {
	case "image/jpeg":
		imageData, err = jpeg.Decode(fp)
	case "image/png":
		imageData, err = png.Decode(fp)
	case "image/webp":
		imageData, err = webp.Decode(fp)
	case "image/gif":
		imageData, err = gif.Decode(fp)
	default:
		return nil, errors.New("unknown image filetype: " + mime.String())
	}
	return imageData, nil

}
