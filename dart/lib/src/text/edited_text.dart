import 'dart:ui' show SemanticsHitTestBehavior;

import 'package:flutter/foundation.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import 'page_field.dart';

/// How the editors that draw their text themselves ask the platform for what
/// is typed. When a web page is read by a screen reader, what is typed goes to
/// the field of the semantics tree, which does not tell the engine what it needs
/// to make deltas: the whole value comes instead.
TextInputConfiguration get editedTextInput => TextInputConfiguration(
  inputType: TextInputType.multiline,
  inputAction: TextInputAction.newline,
  enableDeltaModel: !kIsWeb || !SemanticsBinding.instance.semanticsEnabled || engineFieldUsed,
  autocorrect: false,
  enableSuggestions: false,
);

/// What [e] types when nothing else will write it: the field of the semantics
/// tree gets the focus of the page a frame or more after the editing starts,
/// and what is typed until then only comes as keys.
String? typedBeforeField(KeyEvent e) {
  if (e is KeyUpEvent || !SemanticsBinding.instance.semanticsEnabled || pageFieldFocused) return null;
  final keys = HardwareKeyboard.instance;
  final typed = e.character;
  if (typed == null || typed.isEmpty || typed.codeUnitAt(0) < 0x20 || keys.isControlPressed || keys.isMetaPressed || keys.isAltPressed) return null;
  return typed;
}

/// Shows assistive technologies the text edited in [child], which draws it
/// itself, as a text field. On the web this field is also the one that takes
/// what is typed.
class EditedTextSemantics extends StatelessWidget {
  const EditedTextSemantics({super.key, required this.client, required this.focusNode, required this.label, required this.child});

  /// The editor of the text, null when no text is edited.
  final TextInputClient? client;

  /// The focus of the editor, whose [Focus] leaves its semantics to this.
  final FocusNode focusNode;
  final String label;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final client = this.client;
    final value = client?.currentTextEditingValue;
    final focused = focusNode.hasPrimaryFocus;
    return Stack(
      fit: StackFit.passthrough,
      children: [
        Semantics(
          focusable: value == null ? true : null,
          focused: value == null ? focused : null,
          onFocus: value == null && defaultTargetPlatform != TargetPlatform.iOS ? focusNode.requestFocus : null,
          child: Listener(
            onPointerDown: (_) {
              if (this.client != null && focusNode.hasPrimaryFocus && pageFieldFocused) keepPageField();
            },
            child: child,
          ),
        ),
        if (client != null && value != null)
          Positioned.fill(
            child: _Field(client: client, value: value, focused: focused, label: label, focus: focusNode.requestFocus, textDirection: Directionality.of(context)),
          ),
      ],
    );
  }
}

/// The field itself. [Semantics] does not take a selection, nor merges with the
/// node of one when it lets the pointer through.
class _Field extends LeafRenderObjectWidget {
  const _Field({required this.client, required this.value, required this.focused, required this.label, required this.focus, required this.textDirection});

  final TextInputClient client;
  final TextEditingValue value;
  final bool focused;
  final String label;
  final VoidCallback focus;
  final TextDirection textDirection;

  @override
  RenderObject createRenderObject(BuildContext context) => _RenderField(this);

  @override
  void updateRenderObject(BuildContext context, _RenderField renderObject) => renderObject.field = this;
}

class _RenderField extends RenderBox {
  _RenderField(this._field);

  _Field _field;
  set field(_Field value) {
    _field = value;
    markNeedsSemanticsUpdate();
  }

  @override
  bool get sizedByParent => true;

  @override
  Size computeDryLayout(BoxConstraints constraints) => constraints.biggest;

  @override
  void describeSemanticsConfiguration(SemanticsConfiguration config) {
    super.describeSemanticsConfiguration(config);
    final _Field(:client, :value) = _field;
    config
      ..isSemanticBoundary = true
      ..isTextField = true
      ..isMultiline = true
      // web pages do not give the focus to a field which does not say it
      ..isEnabled = true
      // said focused, it would take the focus of the page from the engine's field
      ..isFocused = _field.focused && !engineFieldUsed
      ..textDirection = _field.textDirection
      ..label = _field.label
      ..value = value.text
      // the pointer is for the text drawn below
      ..hitTestBehavior = SemanticsHitTestBehavior.transparent
      ..onTap = _field.focus
      ..onFocus = _field.focus
      ..onSetSelection = (selection) {
        client.updateEditingValue(value.copyWith(selection: selection));
      }
      ..onSetText = (text) {
        client.updateEditingValue(
          TextEditingValue(
            text: text,
            selection: TextSelection.collapsed(offset: text.length),
          ),
        );
      };
    if (value.selection.isValid) config.textSelection = value.selection;
  }
}
