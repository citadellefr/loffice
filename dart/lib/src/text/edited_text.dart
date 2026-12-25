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
  enableDeltaModel: !(kIsWeb && SemanticsBinding.instance.semanticsEnabled),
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
          child: child,
        ),
        if (client != null && value != null)
          Positioned.fill(
            child: Semantics(
              container: true,
              textField: true,
              multiline: true,
              focusable: true,
              focused: focused,
              label: label,
              value: value.text,
              textDirection: Directionality.of(context),
              // the pointer is for the text drawn below
              hitTestBehavior: SemanticsHitTestBehavior.transparent,
              onTap: focusNode.requestFocus,
              onFocus: focusNode.requestFocus,
              onSetSelection: (selection) => client.updateEditingValue(value.copyWith(selection: selection)),
              onSetText: (text) => client.updateEditingValue(
                TextEditingValue(
                  text: text,
                  selection: TextSelection.collapsed(offset: text.length),
                ),
              ),
              child: _Selected(value.selection),
            ),
          ),
      ],
    );
  }
}

/// Gives the field around it its selection, which [Semantics] does not take.
class _Selected extends LeafRenderObjectWidget {
  const _Selected(this.selection);

  final TextSelection selection;

  @override
  RenderObject createRenderObject(BuildContext context) => _RenderSelected(selection);

  @override
  void updateRenderObject(BuildContext context, _RenderSelected renderObject) => renderObject.selection = selection;
}

class _RenderSelected extends RenderBox {
  _RenderSelected(this._selection);

  TextSelection _selection;
  set selection(TextSelection value) {
    if (value == _selection) return;
    _selection = value;
    markNeedsSemanticsUpdate();
  }

  @override
  bool get sizedByParent => true;

  @override
  Size computeDryLayout(BoxConstraints constraints) => constraints.biggest;

  @override
  void describeSemanticsConfiguration(SemanticsConfiguration config) {
    super.describeSemanticsConfiguration(config);
    config.textSelection = _selection;
  }
}
