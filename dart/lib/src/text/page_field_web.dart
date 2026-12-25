import 'dart:js_interop';

/// Whether a field of the page has its focus: what is typed goes to it.
bool get pageFieldFocused => const ['INPUT', 'TEXTAREA'].contains(_document.activeElement?.tagName);

@JS('document')
external _Document get _document;

extension type _Document._(JSObject _) implements JSObject {
  external _Element? get activeElement;
}

extension type _Element._(JSObject _) implements JSObject {
  external String get tagName;
}
