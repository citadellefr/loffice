import 'dart:convert';
import 'dart:io';
import 'dart:math' as math;
import 'dart:ui' show Tristate;

import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter/semantics.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:loffice/loffice.dart';
import 'package:loffice/src/excel/sheet_view.dart';
import 'package:loffice/src/powerpoint/deck.dart';
import 'package:loffice/src/powerpoint/slide_canvas.dart';
import 'package:loffice/src/powerpoint/slide_painter.dart';
import 'package:loffice/src/text/page_field_io.dart';
import 'package:trame/testing.dart';

/// On the web, once a screen reader is on, the text field of the semantics tree
/// is the one that takes what is typed: without it, letters are lost.
void main() {
  late FakeHub hub;
  late DocSession session;

  Edit fixture(String path) => Edit.fromJson(jsonDecode(File('../testdata/$path.json').readAsStringSync()))!;

  Edit workbook() => Edit([
    Change.create(const Node(id: 'book', type: 'book', key: 'V', attributes: {})),
    Change.create(
      Node(
        id: 'S1',
        type: 'sheet',
        parent: 'book',
        key: 'K',
        attributes: const {'name': 'Feuil1'},
        grid: Grid([
          const Cell(1, 1, {'v': 2}),
        ]),
      ),
    ),
  ]);

  Future<void> settle(WidgetTester tester) async {
    await tester.runAsync(hub.settle);
    await tester.pump();
  }

  Future<void> open(WidgetTester tester, Edit edit, Widget Function() editor, {bool readOnly = false}) async {
    tester.view.physicalSize = const Size(1400, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    hub = FakeHub.tree(edit);
    session = DocSession((id) async {
      final link = await hub.connect(id);
      if (readOnly) (link as FakeLink).down.first['ro'] = true;
      return link;
    })..start();
    addTearDown(session.dispose);
    await tester.pumpWidget(MaterialApp(home: Scaffold(body: editor())));
    await settle(tester);
  }

  Future<void> finish(WidgetTester tester) async {
    await tester.pumpWidget(const SizedBox());
    await tester.pump(const Duration(milliseconds: 100));
  }

  /// The text fields assistive technologies see.
  List<SemanticsNode> fields(WidgetTester tester) {
    final found = <SemanticsNode>[];
    void visit(SemanticsNode node) {
      if (node.getSemanticsData().flagsCollection.isTextField) found.add(node);
      node.visitChildren((child) {
        visit(child);
        return true;
      });
    }

    visit(tester.binding.renderViews.first.owner!.semanticsOwner!.rootSemanticsNode!);
    return found;
  }

  SemanticsData? focusedField(WidgetTester tester) {
    final focused = [
      for (final node in fields(tester))
        if (node.getSemanticsData().flagsCollection.isFocused == Tristate.isTrue) node.getSemanticsData(),
    ];
    expect(focused.length, lessThan(2));
    return focused.firstOrNull;
  }

  void act(WidgetTester tester, SemanticsAction action, Object args) {
    final node = fields(tester).singleWhere((n) => n.getSemanticsData().flagsCollection.isFocused == Tristate.isTrue);
    node.owner!.performAction(node.id, action, args);
  }

  /// Nothing of the page has the focus yet, as right after the editing starts.
  void beforeField() {
    pageFieldFocused = false;
    addTearDown(() => pageFieldFocused = true);
  }

  /// Types a letter as a key, which no field has written.
  Future<void> key(WidgetTester tester, LogicalKeyboardKey key, String typed) => tester.sendKeyEvent(key, character: typed);

  void acts(WidgetTester tester) {
    final data = focusedField(tester)!;
    // web pages disable a field which does not say it is enabled
    expect(data.flagsCollection.isEnabled, Tristate.isTrue);
    expect(data.hasAction(SemanticsAction.setText), isTrue);
    expect(data.hasAction(SemanticsAction.setSelection), isTrue);
  }

  group('docx', () {
    Widget editor() => WordEditor(session: session, media: (_) async => Uint8List(0), title: 'a.docx');
    String text() => hub.doc['1']!.text!.text;

    Future<void> clickText(WidgetTester tester) async {
      final page = find.byType(CustomPaint).evaluate().map((e) => e.renderObject! as RenderBox).firstWhere((b) => b.size.width < 1000 && b.size.height > 1000);
      await tester.tapAt(page.localToGlobal(const Offset(150, 110)));
      await settle(tester);
    }

    testWidgets('shows the text edited as the focused field, which writes it', (tester) async {
      await open(tester, fixture('docx/par-known-styles'), editor);
      expect(focusedField(tester), isNull);
      await clickText(tester);
      await tester.sendKeyEvent(LogicalKeyboardKey.home);
      await tester.pump();
      final before = text();
      var field = focusedField(tester)!;
      expect(field.label, 'Texte du document');
      expect('${field.value}\n', before);
      expect(field.textSelection, const TextSelection.collapsed(offset: 0));
      expect(field.flagsCollection.isMultiline, isTrue);
      acts(tester);

      // to the second paragraph
      await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
      await tester.sendKeyEvent(LogicalKeyboardKey.home);
      await tester.pump();
      final at = before.indexOf('missing');
      expect(focusedField(tester)!.textSelection, TextSelection.collapsed(offset: at));

      act(tester, SemanticsAction.setSelection, {'base': 0, 'extent': 2});
      await tester.pump();
      expect(focusedField(tester)!.textSelection, const TextSelection(baseOffset: 0, extentOffset: 2));
      act(tester, SemanticsAction.setText, 'é${before.substring(0, before.length - 1)}');
      await settle(tester);
      expect(text(), 'é$before');
      field = focusedField(tester)!;
      expect('${field.value}\n', 'é$before');
      await finish(tester);
    });

    testWidgets('a click elsewhere in the text leaves the field the focus of the page', (tester) async {
      pageFieldKept = false;
      await open(tester, fixture('docx/par-known-styles'), editor);
      await clickText(tester);
      expect(pageFieldKept, isFalse);
      await clickText(tester);
      expect(pageFieldKept, isTrue);
      await finish(tester);
    });

    testWidgets('does not take the focus from the field the engine already types in', (tester) async {
      engineFieldUsed = true;
      addTearDown(() => engineFieldUsed = false);
      await open(tester, fixture('docx/par-known-styles'), editor);
      await clickText(tester);
      expect(focusedField(tester), isNull);
      expect('${fields(tester).firstWhere((n) => n.label == 'Texte du document').value}\n', text());
      await finish(tester);
    });

    testWidgets('writes the letters typed before the field has the focus', (tester) async {
      await open(tester, fixture('docx/par-known-styles'), editor);
      await clickText(tester);
      await tester.sendKeyEvent(LogicalKeyboardKey.home);
      final before = text();
      await key(tester, LogicalKeyboardKey.keyA, 'a');
      await settle(tester);
      expect(text(), before);
      beforeField();
      await key(tester, LogicalKeyboardKey.keyA, 'a');
      await key(tester, LogicalKeyboardKey.keyE, 'é');
      await settle(tester);
      expect(text(), 'aé$before');
      await finish(tester);
    });

    testWidgets('shows no field when read-only', (tester) async {
      await open(tester, fixture('docx/par-known-styles'), editor, readOnly: true);
      final before = text();
      await clickText(tester);
      beforeField();
      await key(tester, LogicalKeyboardKey.keyA, 'a');
      await settle(tester);
      expect(fields(tester), isEmpty);
      expect(tester.testTextInput.hasAnyClients, isFalse);
      expect(text(), before);
      await finish(tester);
    });
  });

  group('pptx', () {
    Widget editor() => PresentationEditor(session: session, media: (_) async => Uint8List(0), title: 'a.pptx');
    String text(String shape) => hub.doc[shape]!.text!.text;

    /// Goes into the text of [shape] with a double click.
    Future<void> enter(WidgetTester tester, String shape) async {
      final rect = tester.getRect(find.byType(SlideCanvas));
      final deck = Deck(hub.doc);
      final painter = SlidePainter(deck);
      final scale = math.min((rect.width - 48) / deck.size.width, (rect.height - 48) / deck.size.height);
      final origin = rect.topLeft + Offset((rect.width - deck.size.width * scale) / 2, (rect.height - deck.size.height * scale) / 2);
      final node = hub.doc[shape]!;
      final at = origin + painter.transformOf(node).apply(painter.sizeOf(node)!.center(Offset.zero)) * scale;
      await tester.tapAt(at);
      await tester.pump(const Duration(milliseconds: 50));
      await tester.tapAt(at);
      await settle(tester);
    }

    testWidgets('shows the text edited as the focused field, which writes it', (tester) async {
      await open(tester, fixture('pptx/txt-text'), editor);
      for (final shape in ['s256-2', 's256-3']) {
        await enter(tester, shape);
        final before = text(shape);
        final field = focusedField(tester)!;
        expect(field.label, 'Zone de texte');
        expect('${field.value}\n', before);
        acts(tester);
        act(tester, SemanticsAction.setText, 'é${field.value}');
        await settle(tester);
        expect(text(shape), 'é$before');
        expect(focusedField(tester)!.textSelection, TextSelection.collapsed(offset: before.length));
      }
      await finish(tester);
    });

    testWidgets('writes the letters typed before the field has the focus', (tester) async {
      await open(tester, fixture('pptx/txt-text'), editor);
      await enter(tester, 's256-2');
      await tester.sendKeyDownEvent(LogicalKeyboardKey.controlLeft);
      await tester.sendKeyEvent(LogicalKeyboardKey.home);
      await tester.sendKeyUpEvent(LogicalKeyboardKey.controlLeft);
      final before = text('s256-2');
      beforeField();
      await key(tester, LogicalKeyboardKey.keyA, 'a');
      await key(tester, LogicalKeyboardKey.keyE, 'é');
      await settle(tester);
      expect(text('s256-2'), 'aé$before');
      await finish(tester);
    });

    testWidgets('shows no field when read-only', (tester) async {
      await open(tester, fixture('pptx/txt-text'), editor, readOnly: true);
      final before = text('s256-2');
      await enter(tester, 's256-2');
      beforeField();
      await key(tester, LogicalKeyboardKey.keyA, 'a');
      await settle(tester);
      expect(fields(tester), isEmpty);
      expect(tester.testTextInput.hasAnyClients, isFalse);
      expect(text('s256-2'), before);
      await finish(tester);
    });
  });

  group('xlsx', () {
    Widget editor() => SpreadsheetEditor(session: session, title: 'a.xlsx');
    Object? cell(int row, int col) => hub.doc['S1']!.grid!.cell(row, col)?['v'];

    testWidgets('shows the cell edited as the focused field', (tester) async {
      await open(tester, workbook(), editor);
      expect(focusedField(tester), isNull);
      await tester.sendKeyEvent(LogicalKeyboardKey.f2);
      await settle(tester);
      // the field built by this frame has the focus at the next one
      await tester.pump();
      expect(focusedField(tester)!.value, '2');
      expect(focusedField(tester)!.label, 'Cellule A1');
      acts(tester);

      // the name follows the cell edited
      await tester.sendKeyEvent(LogicalKeyboardKey.escape);
      await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
      await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
      await tester.sendKeyEvent(LogicalKeyboardKey.arrowRight);
      await tester.sendKeyEvent(LogicalKeyboardKey.f2);
      await settle(tester);
      await tester.pump();
      expect(focusedField(tester)!.label, 'Cellule B3');
      await finish(tester);
    });

    testWidgets('writes what is typed before the field of the cell is there', (tester) async {
      await open(tester, workbook(), editor);
      beforeField();
      // no frame in between
      await key(tester, LogicalKeyboardKey.keyA, 'a');
      await key(tester, LogicalKeyboardKey.keyE, 'é');
      await key(tester, LogicalKeyboardKey.keyB, 'b');
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await settle(tester);
      expect(cell(1, 1), 'aéb');
      expect(cell(2, 1), isNull);
      await finish(tester);
    });

    testWidgets('keeps an accent composed right after a double click', (tester) async {
      await open(tester, workbook(), editor);
      final view = tester.state<SheetViewState>(find.byType(SheetView));
      final a1 = tester.getTopLeft(find.byType(SheetView)) + Offset(view.screenX(1) + 20, view.screenY(1) + 8);
      await tester.tapAt(a1);
      await tester.pump(kDoubleTapMinTime);
      await tester.tapAt(a1);
      // a key before the field of the cell is there, then a dead key once it is
      beforeField();
      await key(tester, LogicalKeyboardKey.keyD, 'd');
      await tester.pump();
      await tester.pump();
      pageFieldFocused = true;
      final typed = tester.testTextInput.editingState!['text'] as String;
      for (final accent in ['^', 'ê']) {
        tester.testTextInput.updateEditingValue(
          TextEditingValue(
            text: '$typed$accent',
            selection: TextSelection.collapsed(offset: typed.length + 1),
            composing: TextRange(start: typed.length, end: typed.length + 1),
          ),
        );
        await tester.pump();
      }
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await settle(tester);
      expect(cell(1, 1), '2dê');
      await finish(tester);
    });

    testWidgets('shows only the name of the cell as a field when read-only', (tester) async {
      await open(tester, workbook(), editor, readOnly: true);
      beforeField();
      await key(tester, LogicalKeyboardKey.keyA, 'a');
      await tester.sendKeyEvent(LogicalKeyboardKey.f2);
      await settle(tester);
      expect([for (final f in fields(tester)) f.getSemanticsData().value], ['A1']);
      expect(find.bySemanticsLabel('2'), findsOneWidget);
      expect(cell(1, 1), 2);
      await finish(tester);
    });
  });
}
