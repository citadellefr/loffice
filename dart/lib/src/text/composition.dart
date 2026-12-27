import 'dart:async';

import 'package:flutter/services.dart';
import 'package:trame/trame.dart';

import 'page_field.dart';

/// What the platform is composing, after a dead key or in an input method:
/// what goes on with it is one step of undo, however long it waits. The
/// browser says what it composes and not when it ends, so an edit goes on
/// with a composition only when it changes what was composed. It is forgotten
/// as soon as the text or the selection changes otherwise.
class Composition {
  String? _flow;

  /// The offsets composed in [_flow], empty when nothing is.
  TextRange _range = TextRange.empty;
  (String?, int, int)? _selection;

  /// The last change of the document, until it is said to be of another.
  Edit? _unowned;
  StreamSubscription<Edit>? _changes;
  StreamSubscription<({Edit edit, DocPeer? author})>? _authored;

  /// [value] with the range being composed, which the field of the semantics
  /// tree leaves out on the web: it is what was composed just before the caret.
  static TextEditingValue read(TextEditingValue value) {
    final text = pageComposing;
    final selection = value.selection;
    if (value.composing.isValid || text == null || !selection.isValid || !selection.isCollapsed) return value;
    final end = selection.extentOffset, start = end - text.length;
    if (start < 0 || value.text.substring(start, end) != text) return value;
    return value.copyWith(
      composing: TextRange(start: start, end: end),
    );
  }

  /// Follows the changes of [session]: ours forget what is composed, those
  /// of others only when they move the selection, which [selected] sees.
  void watch(DocSession session) {
    watchPageComposition();
    _changes = session.changes.listen((edit) {
      if (_unowned != null) clear();
      _unowned = edit;
    });
    _authored = session.authored.listen((change) {
      if (identical(change.edit, _unowned)) _unowned = null;
    });
  }

  void dispose() {
    unawaited(_changes?.cancel());
    unawaited(_authored?.cancel());
  }

  /// Whether the platform replacing [start] to [end] of [flow] by [put], then
  /// composing [composing], goes on with what it was composing: it takes it
  /// back or replaces it, or composes from the same place.
  bool continues(String flow, int start, int end, String put, TextRange composing) {
    if (_unowned != null || _range.isCollapsed || flow != _flow || start < _range.start || end > _range.end) return false;
    if (composing.isValid && !composing.isCollapsed) return composing.start == _range.start;
    // a page says when it takes back what it composes: not saying so, it erases
    if (pageSaysComposing && put.isEmpty && !composing.isValid) return false;
    return start < end;
  }

  /// Retains what an edit of the platform left composed. The platform had its
  /// caret at [platform] when [flow] now has its selection at [base] and
  /// [extent]: tracked changes leave more text than it says.
  void edited(String? flow, TextRange composing, TextSelection platform, int base, int extent) {
    clear();
    if (flow == null || !composing.isValid || composing.isCollapsed || !platform.isValid) return;
    final shift = extent - platform.extentOffset;
    _flow = flow;
    _range = TextRange(start: composing.start + shift, end: composing.end + shift);
    _selection = (flow, base, extent);
  }

  /// The platform says what it composes without changing the text.
  void updated(TextRange composing) {
    if (composing != _range) clear();
  }

  void selected(String? flow, int base, int extent) {
    if (_selection != (flow, base, extent)) clear();
  }

  void clear() {
    _flow = null;
    _range = TextRange.empty;
    _selection = null;
    _unowned = null;
  }
}
