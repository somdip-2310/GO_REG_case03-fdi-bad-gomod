package main

import (
	"image/color"
	"log"
	"os"
	"reflect"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"github.com/kitech/gopp"

	"github.com/envsh/gouifonts/fangzhenhei"
)

var _ = fangzhenhei.ResourceFangzhenheiTtf

// see https://github.com/lusingander/fyne-font-example

/*
	depends: bundle_myfont_gen.go
	a := app.New()
	a.Settings().SetTheme(&myTheme{})
*/

type myTheme struct{}

var _ fyne.Theme = (*myTheme)(nil)

// return bundled font resource
func (*myTheme) Font(s fyne.TextStyle) fyne.Resource {
	if s.Monospace {
		return theme.DefaultTheme().Font(s)
	}
	if s.Bold {
		if s.Italic {
			return theme.DefaultTheme().Font(s)
		}
		return fangzhenhei.ResourceFangzhenheiTtf
		// return resourceHeiTtf
		// return resourceArialUnicodeTtf
		// return resourceMplus1cBoldTtf
	}
	if s.Italic {
		return theme.DefaultTheme().Font(s)
	}
	return fangzhenhei.ResourceFangzhenheiTtf
	// return resourceHeiTtf
	// return resourceArialUnicodeTtf // 2M
	// return resourceMplus1cRegularTtf // 20M
}

func (*myTheme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	return theme.DefaultTheme().Color(n, v)
}

func (*myTheme) Icon(n fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(n)
}

func (*myTheme) Size(n fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(n)
}

// ////
// 这种方式比上面的方式使用更少的内存。。。
func myinitfont() {
	if false {
		os.Setenv("FYNE_FONT", getfont())
		// os.Setenv("FYNE_FONT_MONOSPACE", getfont())
		// os.Setenv("FYNE_FONT_SYMBOL", getfont())
	} else { // 这个还是好一些
		fontfile := os.Getenv("FYNE_FONT")
		if fontfile != "" {
			r, err := fyne.LoadResourceFromPath(fontfile)
			gopp.ErrPrint(err, fontfile)
			if r != nil {
				log.Println("load font ok", fontfile)
			}
			r2 := r.(*fyne.StaticResource)
			t := theme.DefaultTheme()

			bt := (*builtinTheme)(reflect.ValueOf(t).UnsafePointer())
			log.Println(bt)
			bt.regular = r2
			bt.bold = r2
			bt.italic = r2
			bt.boldItalic = r2

			os.Unsetenv("FYNE_FONT")
		} else {
			r := fangzhenhei.ResourceFangzhenheiTtf

			r2 := r // r.(*fyne.StaticResource)
			t := theme.DefaultTheme()

			bt := (*builtinTheme)(reflect.ValueOf(t).UnsafePointer())
			log.Println(bt)
			bt.regular = r2
			bt.bold = r2
			bt.italic = r2
			bt.boldItalic = r2
		}
	}
}
