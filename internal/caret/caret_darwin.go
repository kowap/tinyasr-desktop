// Package caret находит текстовый курсор в активном приложении через Accessibility.
package caret

import (
	"math"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	encodingUTF8 = 0x08000100
	valueCGPoint = 1
	valueCGSize  = 2
	valueCGRect  = 3
)

// Rect в экранных координатах, начало сверху слева.
type Rect struct{ X, Y, W, H float64 }

var (
	systemWide func() uintptr
	setTimeout func(element uintptr, seconds float32) int32
	copyAttr   func(element, attr uintptr, value *uintptr) int32
	copyParam  func(element, attr, param uintptr, value *uintptr) int32
	getValue   func(value uintptr, kind uint32, out unsafe.Pointer) bool
	newString  func(alloc uintptr, s string, encoding uint32) uintptr
	release    func(ref uintptr)

	loadOnce                              sync.Once
	loadErr                               error
	system                                uintptr
	attrFocused, attrRange, attrBoundsFor uintptr
	attrPosition, attrSize                uintptr
)

func load() {
	ax, err := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_GLOBAL)
	if err != nil {
		loadErr = err
		return
	}
	cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_GLOBAL)
	if err != nil {
		loadErr = err
		return
	}
	purego.RegisterLibFunc(&systemWide, ax, "AXUIElementCreateSystemWide")
	purego.RegisterLibFunc(&setTimeout, ax, "AXUIElementSetMessagingTimeout")
	purego.RegisterLibFunc(&copyAttr, ax, "AXUIElementCopyAttributeValue")
	purego.RegisterLibFunc(&copyParam, ax, "AXUIElementCopyParameterizedAttributeValue")
	purego.RegisterLibFunc(&getValue, ax, "AXValueGetValue")
	purego.RegisterLibFunc(&newString, cf, "CFStringCreateWithCString")
	purego.RegisterLibFunc(&release, cf, "CFRelease")

	system = systemWide()
	// Зависшее чужое приложение не должно тормозить запись.
	setTimeout(system, 0.2)
	attrFocused = newString(0, "AXFocusedUIElement", encodingUTF8)
	attrPosition = newString(0, "AXPosition", encodingUTF8)
	attrSize = newString(0, "AXSize", encodingUTF8)
	attrRange = newString(0, "AXSelectedTextRange", encodingUTF8)
	attrBoundsFor = newString(0, "AXBoundsForRange", encodingUTF8)
}

// Find anchors to the focused field in compact editors, or the insertion
// point in a full document. Only geometry is read, never the user's text.
func Find() (r Rect, ok bool) {
	loadOnce.Do(load)
	if loadErr != nil {
		return r, false
	}
	var element, textRange, bounds uintptr
	if copyAttr(system, attrFocused, &element) != 0 {
		return r, false
	}
	defer release(element)
	if copyAttr(element, attrRange, &textRange) != 0 {
		return r, false
	}
	defer release(textRange)
	if field, ok := fieldBounds(element); ok {
		return field, true
	}
	if copyParam(element, attrBoundsFor, textRange, &bounds) != 0 {
		return r, false
	}
	defer release(bounds)
	// Некоторые приложения отвечают пустым прямоугольником.
	if !getValue(bounds, valueCGRect, unsafe.Pointer(&r)) || !r.valid() {
		return r, false
	}
	return r, true
}

func (r Rect) valid() bool {
	return r.W >= 0 && r.H > 0 && !math.IsNaN(r.X+r.Y+r.W+r.H) && !math.IsInf(r.X+r.Y+r.W+r.H, 0)
}

func fieldBounds(element uintptr) (Rect, bool) {
	var size, position uintptr
	if copyAttr(element, attrSize, &size) != 0 {
		return Rect{}, false
	}
	defer release(size)
	var dimensions, origin [2]float64
	if !getValue(size, valueCGSize, unsafe.Pointer(&dimensions)) || dimensions[0] < 40 || dimensions[1] > 200 {
		return Rect{}, false
	}
	if copyAttr(element, attrPosition, &position) != 0 {
		return Rect{}, false
	}
	defer release(position)
	if !getValue(position, valueCGPoint, unsafe.Pointer(&origin)) {
		return Rect{}, false
	}
	r := Rect{origin[0], origin[1], dimensions[0], dimensions[1]}
	return r, r.valid()
}
