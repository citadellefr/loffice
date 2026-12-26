import 'dart:js_interop';

/// Whether a field of the page has its focus: what is typed goes to it.
bool get pageFieldFocused => const ['INPUT', 'TEXTAREA'].contains(_document.activeElement?.tagName);

/// Whether what is typed goes to a field the engine made for itself. It chooses
/// once, the first time something is typed in the page: when assistive
/// technologies come later, the field of the semantics tree takes nothing.
bool get engineFieldUsed => _engineFieldUsed = _engineFieldUsed || _document.querySelector('.flt-text-editing') != null;
bool _engineFieldUsed = false;

/// The text the last input of a field of the page was composing, null when it
/// was not: the field of the semantics tree does not tell the engine.
String? get pageComposing => _composing;
String? _composing, _composition;
var _watched = false;

/// Starts keeping [pageComposing]: to be called before anything is typed.
void watchPageComposition() {
  if (_watched) return;
  _watched = true;
  // the document hears an input before the engine does, on the field itself
  final options = _ListenerOptions(capture: true);
  void listen(String type, void Function(_Event) heard) => _document.addEventListener(type, heard.toJS, options);
  listen('compositionstart', (_) => _composition = null);
  listen('compositionupdate', (e) => _composition = e.data);
  listen('compositionend', (_) => _composition = null);
  listen('input', (_) => _composing = _composition);
}

/// Leaves the focus to the field that has it when the pointer now going down
/// clicks: the page would give it to what is under the pointer, and the engine
/// then takes it from the field once more, after the editor has given it back.
void keepPageField() {
  final done = _AbortController();
  final options = _ListenerOptions(capture: true, signal: done.signal);
  _document.addEventListener(
    'mousedown',
    ((_Event e) {
      e.preventDefault();
      done.abort();
    }).toJS,
    options,
  );
  // a finger that scrolls does not click: the next pointer is another matter
  _document.addEventListener('pointerdown', ((_Event e) => done.abort()).toJS, options);
}

@JS('document')
external _Document get _document;

extension type _Document._(JSObject _) implements JSObject {
  external _Element? get activeElement;
  external _Element? querySelector(String selectors);
  external void addEventListener(String type, JSFunction listener, _ListenerOptions options);
}

extension type _Element._(JSObject _) implements JSObject {
  external String get tagName;
}

extension type _Event._(JSObject _) implements JSObject {
  external void preventDefault();
  external String? get data;
}

@JS('AbortController')
extension type _AbortController._(JSObject _) implements JSObject {
  external factory _AbortController();
  external JSObject get signal;
  external void abort();
}

extension type _ListenerOptions._(JSObject _) implements JSObject {
  external factory _ListenerOptions({bool capture, JSObject signal});
}
