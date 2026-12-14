package sdl

import "unsafe"

// Text input control, per window.
//
// Why this exists at all: SDL_StartTextInput is called once when a window is
// created, which is enough on the desktop (it is what makes the platform deliver
// text events at all). On mobile it is not, because the SOFT KEYBOARD is raised
// by the OS only while text input is active — so leaving it on permanently gives
// a keyboard that never goes away, and turning it on only at startup gives one
// that never appears when a field is actually focused.
//
// And there is a second half that is easy to miss: Android refuses to serve the
// IME unless the input area is a non-degenerate rect. SDL implements its Android
// text input with a hidden "dummy edit" view sized from SDL_SetTextInputArea, and
// with no area that view is 0x0 — the InputMethodManager logs
//
//	Ignoring showSoftInput() as view=SDLDummyEdit{... 0,0-0,0} is not served.
//
// and the keyboard silently never shows. So the area is not a nicety for
// avoiding the keyboard covering the field; it is what makes the keyboard appear
// at all.

// SDL3_SetTextInputArea is registered with the rest of the SDL3 entry points.
var SDL3_SetTextInputArea func(win unsafe.Pointer, rect unsafe.Pointer, cursor int32) bool

// sdlTextInputProps is the primitive keyboard request stored by
// SetTextInputProps (no core import in this module).
type sdlTextInputProps struct {
	Type           int32
	Capitalization int32
	Autocorrect    bool
	AutocorrectSet bool
	Multiline      bool
}

// SDL3 property-based text input (SDL 3.2+): lets a field request its
// keyboard flavour (email/number/password/…) instead of plain text.
var (
	SDL3_StartTextInputWithProperties func(win unsafe.Pointer, props uint32) bool
	SDL3_CreateProperties             func() uint32
	SDL3_SetNumberProperty            func(props uint32, name string, value int64) bool
	SDL3_SetBooleanProperty           func(props uint32, name string, value bool) bool
	SDL3_DestroyProperties            func(props uint32)
)

// SDL text-input property keys (SDL_keyboard.h).
const (
	sdlPropTextInputType        = "SDL.textinput.type"
	sdlPropTextInputCapital     = "SDL.textinput.capitalization"
	sdlPropTextInputAutocorrect = "SDL.textinput.autocorrect"
	sdlPropTextInputMultiline   = "SDL.textinput.multiline"
)

// SDL_TextInputType values (SDL_keyboard.h).
const (
	sdlTextInputText                  = 0
	sdlTextInputTextName              = 1
	sdlTextInputTextEmail             = 2
	sdlTextInputTextUsername          = 3
	sdlTextInputTextPasswordHidden    = 4
	sdlTextInputTextPasswordVisible   = 5
	sdlTextInputNumber                = 6
	sdlTextInputNumberPasswordHidden  = 7
	sdlTextInputNumberPasswordVisible = 8
)

// SetTextInput turns text input on or off for this window and says where the
// text is being edited.
//
// area is in window coordinates. A degenerate area (non-positive size) is
// clamped to a 1x1 rect at the clamped position: Android's dummy edit view
// must be non-empty or the IME refuses to serve it, and a zero-size rect
// here used to poison SDL's "keyboard shown" state permanently.
func (w *Window) SetTextInput(active bool, x, y, width, height int32) {
	h := w.osHandle()
	if h == nil || h.win == nil {
		return
	}
	if !active {
		if SDL3_StopTextInput != nil {
			SDL3_StopTextInput(h.win)
		}
		return
	}
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	// The area must be set BEFORE starting: SDL's Android backend sizes the dummy
	// edit from it inside showTextInput.
	if SDL3_SetTextInputArea != nil {
		rect := [4]int32{x, y, width, height}
		SDL3_SetTextInputArea(h.win, unsafe.Pointer(&rect[0]), 0)
	}
	// Typed start when the app requested keyboard properties;
	// otherwise the plain start (identical behaviour, incl. desktop).
	if props := w.textInputProps; props.Type != 0 || props.AutocorrectSet || props.Multiline || props.Capitalization != 0 {
		if SDL3_StartTextInputWithProperties != nil && SDL3_CreateProperties != nil {
			id := SDL3_CreateProperties()
			if id != 0 {
				if SDL3_SetNumberProperty != nil {
					SDL3_SetNumberProperty(id, sdlPropTextInputType, int64(props.Type))
					SDL3_SetNumberProperty(id, sdlPropTextInputCapital, int64(props.Capitalization))
				}
				if SDL3_SetBooleanProperty != nil {
					SDL3_SetBooleanProperty(id, sdlPropTextInputAutocorrect, props.Autocorrect)
					SDL3_SetBooleanProperty(id, sdlPropTextInputMultiline, props.Multiline)
				}
				SDL3_StartTextInputWithProperties(h.win, id)
				if SDL3_DestroyProperties != nil {
					SDL3_DestroyProperties(id)
				}
				return
			}
		}
	}
	if SDL3_StartTextInput != nil {
		SDL3_StartTextInput(h.win)
	}
}

// sdlTextInputTypeFor is identity: callers pass SDL_TEXTINPUT_TYPE
// values directly (the shim maps platform types). Kept as the single
// translation point for future SDL enum drift.
func sdlTextInputTypeFor(t int32) int32 { return t }

// SetTextInputProps records the focused field's requested keyboard
// flavour; the next SetTextInput(true, …) starts text input with them
// via SDL_StartTextInputWithProperties. Primitives only (this module
// does not import core): typ is the SDL_TEXTINPUT_TYPE value,
// capitalization the SDL_CAPITALIZE_* value.
func (w *Window) SetTextInputProps(typ, capitalization int32, autocorrect bool, multiline bool) {
	w.textInputProps = sdlTextInputProps{Type: typ, Capitalization: capitalization, Autocorrect: autocorrect, Multiline: multiline}
}

// TextInputArea reports the window's current text-input area as SDL has it, for
// diagnostics. It returns false when SDL cannot be asked.
func (w *Window) TextInputArea() (x, y, width, height int32, ok bool) {
	h := w.osHandle()
	if h == nil || h.win == nil || SDL3_GetTextInputArea == nil {
		return 0, 0, 0, 0, false
	}
	var rect [4]int32
	if !SDL3_GetTextInputArea(h.win, unsafe.Pointer(&rect[0]), nil) {
		return 0, 0, 0, 0, false
	}
	return rect[0], rect[1], rect[2], rect[3], true
}

// SDL3_GetTextInputArea is registered with the rest of the SDL3 entry points.
var SDL3_GetTextInputArea func(win unsafe.Pointer, rect unsafe.Pointer, cursor *int32) bool
