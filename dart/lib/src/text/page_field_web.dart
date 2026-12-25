import 'dart:js_interop';

/// Whether a field of the page has its focus: what is typed goes to it.
bool get pageFieldFocused => const ['INPUT', 'TEXTAREA'].contains(_document.activeElement?.tagName);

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
  external void addEventListener(String type, JSFunction listener, _ListenerOptions options);
}

extension type _Element._(JSObject _) implements JSObject {
  external String get tagName;
}

extension type _Event._(JSObject _) implements JSObject {
  external void preventDefault();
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
