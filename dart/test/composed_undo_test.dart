import 'dart:convert';
import 'dart:io';
import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:loffice/loffice.dart';
import 'package:loffice/src/powerpoint/deck.dart';
import 'package:loffice/src/powerpoint/slide_canvas.dart';
import 'package:loffice/src/powerpoint/slide_painter.dart';
import 'package:loffice/src/text/page_field.dart';
import 'package:trame/testing.dart';

/// Ctrl+Z after an accent composed slowly: the browser says what it composes,
/// "^" then "ê" in its place, and nothing when it ends.
enum Input {
  deltas('deltas'),
  whole('whole values'),

  /// The field of the semantics tree, whose values carry no composing range.
  semantics('the semantics field');

  const Input(this.label);
  final String label;
}

void main() {
  late FakeHub hub;
  late DocSession session;
  late String flow;

  Edit fixture(String path) => Edit.fromJson(jsonDecode(File('../testdata/$path.json').readAsStringSync()))!;

  Future<void> settle(WidgetTester tester) async {
    await tester.runAsync(hub.settle);
    await tester.pump();
  }

  /// trame tells the pauses apart by the clock of the machine.
  Future<void> pause(WidgetTester tester) => tester.runAsync(() => Future.delayed(const Duration(milliseconds: 850)));

  Future<void> start(WidgetTester tester, Edit edit, Widget Function() editor) async {
    tester.view.physicalSize = const Size(1400, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    hub = FakeHub.tree(edit);
    session = DocSession(hub.connect)..start();
    addTearDown(session.dispose);
    await tester.pumpWidget(MaterialApp(home: Scaffold(body: editor())));
    await settle(tester);
  }

  Future<void> docx(WidgetTester tester, {bool tracked = false}) async {
    await start(tester, fixture('docx/par-known-styles'), () => WordEditor(session: session, media: (_) async => Uint8List(0), title: 'a.docx'));
    if (tracked) {
      session.edit(
        Edit([
          Change.set('doc', attributes: const {'track': true}),
        ]),
      );
      await settle(tester);
    }
    final page = find.byWidgetPredicate((w) => w is CustomPaint && w.size.width < 1000 && w.size.height > 1000).first;
    await tester.tapAt(tester.getTopLeft(page) + const Offset(150, 110));
    await settle(tester);
    flow = '1';
  }

  Future<void> pptx(WidgetTester tester) async {
    await start(tester, fixture('pptx/tbl-cell'), () => PresentationEditor(session: session, media: (_) async => Uint8List(0), title: 'a.pptx'));
    final slide = hub.doc.children('deck').firstWhere((n) => n.type == 'slide');
    final frame = hub.doc.children(slide.id).firstWhere((n) => n.attributes['frame'] == 'table');
    final deck = Deck(hub.doc);
    final painter = SlidePainter(deck);
    final table = painter.tableOf(frame)!;
    flow = hub.doc.children(hub.doc.children(frame.id)[1].id)[1].id;
    final rect = tester.getRect(find.byType(SlideCanvas));
    final scale = math.min((rect.width - 48) / deck.size.width, (rect.height - 48) / deck.size.height);
    final origin = rect.topLeft + Offset((rect.width - deck.size.width * scale) / 2, (rect.height - deck.size.height * scale) / 2);
    await tester.tapAt(origin + painter.transformOf(frame).apply(table.cells[flow]!.rect.center) * scale);
    await settle(tester);
  }

  Future<void> finish(WidgetTester tester) async {
    await tester.pumpWidget(const SizedBox());
    await tester.pump(const Duration(milliseconds: 100));
  }

  String text() => hub.doc[flow]!.text!.text;

  TextEditingValue held(WidgetTester tester) => TextEditingValue.fromJSON(tester.testTextInput.editingState!);

  Future<void> control(WidgetTester tester, LogicalKeyboardKey key) async {
    await tester.sendKeyDownEvent(LogicalKeyboardKey.controlLeft);
    await tester.sendKeyEvent(key);
    await tester.sendKeyUpEvent(LogicalKeyboardKey.controlLeft);
    await settle(tester);
  }

  Future<String> undo(WidgetTester tester) async {
    await control(tester, LogicalKeyboardKey.keyZ);
    return text();
  }

  /// The platform replacing [start] to [end] of what it holds by [put], which
  /// it goes on composing when [composing]; [plain] when no composition is
  /// behind it. A page giving one up says that it composes nothing, there.
  Future<void> give(WidgetTester tester, Input input, int start, int end, String put, {bool composing = false, bool plain = false}) async {
    final old = held(tester).text;
    final selection = TextSelection.collapsed(offset: start + put.length);
    final givenUp = pageSaysComposing && put.isEmpty && !plain;
    final range = (composing || givenUp) && input != Input.semantics ? TextRange(start: start, end: start + put.length) : TextRange.empty;
    // the page says nothing was left composed with an empty text
    pageComposing = input == Input.semantics && !plain && (composing || put.isEmpty) ? put : null;
    if (input == Input.deltas) {
      await tester.binding.defaultBinaryMessenger.handlePlatformMessage(
        SystemChannels.textInput.name,
        SystemChannels.textInput.codec.encodeMethodCall(
          MethodCall('TextInputClient.updateEditingStateWithDeltas', [
            -1,
            {
              'deltas': [
                {
                  'oldText': old,
                  'deltaText': put,
                  'deltaStart': start,
                  'deltaEnd': end,
                  'selectionBase': selection.baseOffset,
                  'selectionExtent': selection.extentOffset,
                  'composingBase': range.start,
                  'composingExtent': range.end,
                },
              ],
            },
          ]),
        ),
        (_) {},
      );
    } else {
      tester.testTextInput.updateEditingValue(TextEditingValue(text: old.replaceRange(start, end, put), selection: selection, composing: range));
    }
    await settle(tester);
  }

  // as in a page, where the defect of an erasure joined to the accent was
  setUp(() => pageSaysComposing = true);
  tearDown(() => pageSaysComposing = false);

  for (final (kind, open) in [('docx', docx), ('pptx', pptx)]) {
    for (final input in Input.values) {
      group('$kind, ${input.label}:', () {
        Future<void> replace(WidgetTester tester, int start, int end, String put, {bool composing = false}) => give(tester, input, start, end, put, composing: composing);

        /// A key at the caret.
        Future<void> type(WidgetTester tester, String put, {bool composing = false}) {
          final at = held(tester).selection.extentOffset;
          return replace(tester, at, at, put, composing: composing);
        }

        /// What was composed, just before the caret, taken back for [put].
        Future<void> compose(WidgetTester tester, String put, {bool composing = true}) {
          final at = held(tester).selection.extentOffset;
          return replace(tester, at - 1, at, put, composing: composing);
        }

        /// "S" then, after a pause, the dead key.
        Future<(String, String)> accent(WidgetTester tester) async {
          final before = text();
          await type(tester, 'S');
          final typed = text();
          await pause(tester);
          await type(tester, '^', composing: true);
          await pause(tester);
          return (before, typed);
        }

        testWidgets('a slow accent is one step', (tester) async {
          await open(tester);
          final (before, typed) = await accent(tester);
          await compose(tester, 'ê');
          final done = text();
          expect(done, typed.replaceFirst('S', 'Sê'));
          expect(await undo(tester), typed);
          await control(tester, LogicalKeyboardKey.keyY);
          expect(text(), done);
          await undo(tester);
          expect(await undo(tester), before);
          await finish(tester);
        });

        testWidgets('what comes after an accent is a step of its own', (tester) async {
          await open(tester);
          final (_, typed) = await accent(tester);
          await compose(tester, 'ê');
          final first = text();
          // another accent right after, then a letter while "î" still shows composed
          await pause(tester);
          await type(tester, '^', composing: true);
          await pause(tester);
          await compose(tester, 'î');
          final second = text();
          await pause(tester);
          await type(tester, 't');
          expect(await undo(tester), second);
          expect(await undo(tester), first);
          expect(await undo(tester), typed);
          await finish(tester);
        });

        testWidgets('the cursor moved, the accent is not joined to what was composed', (tester) async {
          await open(tester);
          final (_, typed) = await accent(tester);
          final dead = text();
          await tester.sendKeyEvent(LogicalKeyboardKey.arrowLeft);
          await tester.sendKeyEvent(LogicalKeyboardKey.arrowRight);
          await tester.pump();
          await compose(tester, 'ê');
          expect(await undo(tester), dead);
          expect(await undo(tester), typed);
          await finish(tester);
        });

        testWidgets('a change from the ribbon ends the composition', (tester) async {
          await open(tester);
          await accent(tester);
          final dead = text();
          final unaligned = '${hub.doc[flow]!.text}';
          await tester.tap(find.byIcon(Icons.format_align_center).first);
          await settle(tester);
          // long enough for trame to keep "ê" apart from the button's step
          await pause(tester);
          await compose(tester, 'ê');
          expect(await undo(tester), dead);
          // one Ctrl+Z took the accent only: the text is still centred
          expect('${hub.doc[flow]!.text}', isNot(unaligned));
          await finish(tester);
        });

        testWidgets('another writer ends the composition only when they move it', (tester) async {
          await open(tester);
          final other = DocSession(hub.connect)..start();
          addTearDown(other.dispose);
          await settle(tester);
          Future<void> write(int at) async {
            other.edit(
              Edit([
                Change.text(
                  flow,
                  Delta()
                    ..retain(at)
                    ..insert('X'),
                ),
              ]),
            );
            await settle(tester);
          }

          final (_, typed) = await accent(tester);
          // after what is composed: the accent is still one step
          await write(text().length - 1);
          await compose(tester, 'ê');
          expect(await undo(tester), '${typed.substring(0, typed.length - 1)}X\n');

          await pause(tester);
          await type(tester, '^', composing: true);
          await pause(tester);
          await write(0);
          final dead = text();
          await compose(tester, 'ê');
          expect(await undo(tester), dead);
          await finish(tester);
        });

        // outside a page, giving it up may say nothing of what is composed
        for (final (where, inPage) in [('', true), (' outside a page', false)]) {
          testWidgets('an accent given up$where leaves no dead key in the history', (tester) async {
            pageSaysComposing = inPage;
            await open(tester);
            final (before, typed) = await accent(tester);
            await compose(tester, '', composing: false);
            expect(text(), typed);
            final seen = [await undo(tester), await undo(tester)];
            expect(seen, everyElement(anyOf(typed, before)));
            expect(seen.last, before);
            await finish(tester);
          });
        }

        testWidgets('erasing the accent later is a step of its own', (tester) async {
          await open(tester);
          await accent(tester);
          await compose(tester, 'ê');
          final done = text();
          await pause(tester);
          await tester.sendKeyEvent(LogicalKeyboardKey.backspace);
          await settle(tester);
          expect(text(), isNot(done));
          expect(await undo(tester), done);
          await finish(tester);
        });

        testWidgets('erasing the accent through the text input is a step of its own', (tester) async {
          await open(tester);
          await accent(tester);
          await compose(tester, 'ê');
          final done = text();
          await pause(tester);
          final at = held(tester).selection.extentOffset;
          await give(tester, input, at - 1, at, '', plain: true);
          expect(text(), isNot(done));
          expect(await undo(tester), done);
          await finish(tester);
        });
      });
    }
  }

  for (final input in Input.values) {
    testWidgets('docx, tracked changes, ${input.label}: a slow accent over a selection is one step', (tester) async {
      await docx(tester, tracked: true);
      final before = text();
      await tester.sendKeyDownEvent(LogicalKeyboardKey.shiftLeft);
      await tester.sendKeyEvent(LogicalKeyboardKey.arrowRight);
      await tester.sendKeyEvent(LogicalKeyboardKey.arrowRight);
      await tester.sendKeyUpEvent(LogicalKeyboardKey.shiftLeft);
      await tester.pump();

      Future<void> replace(int start, int end, String put) => give(tester, input, start, end, put, composing: true);

      final selected = held(tester).selection;
      expect(selected.end - selected.start, 2);
      await replace(selected.start, selected.end, '^');
      // the text struck stays: the caret is after it
      final at = held(tester).selection.extentOffset;
      expect(held(tester).text[at - 1], '^');
      expect(at, selected.end + 1);
      await pause(tester);
      await replace(at - 1, at, 'ê');
      expect(text(), '${before.substring(0, selected.end)}ê${before.substring(selected.end)}');
      expect(await undo(tester), before);
      await finish(tester);
    });
  }
}
