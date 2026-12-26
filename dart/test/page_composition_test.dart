import 'package:flutter_test/flutter_test.dart';
import 'package:loffice/src/text/page_composition.dart';

void main() {
  late PageComposition page;
  setUp(() => page = PageComposition());

  /// What is composed after each input of [events], each a type and its data.
  List<String?> inputs(List<(String, String?)> events) => [
    for (final (type, data) in events)
      if ((page..heard(type, data), type).$2 == 'input') page.composing,
  ];

  const start = ('compositionstart', ''), end = ('compositionend', '');
  (String, String) update(String text) => ('compositionupdate', text);
  // the data of an input is not what is composed
  const input = ('input', 'x');

  test('a composition committed', () {
    expect(inputs([start, update('^'), input, update('ê'), input, end]), ['^', 'ê']);
    // nothing is said when it ends: it is the next input that tells
    expect(page.composing, 'ê');
    expect(inputs([input]), [null]);
  });

  test('a composition given up', () {
    expect(inputs([start, update('^'), input, update(''), input, end, input]), ['^', '', null]);
  });

  test('typing without a composition', () {
    expect(inputs([input, input]), [null, null]);
  });

  test('two compositions in a row', () {
    expect(inputs([start, update('^'), input, update('ê'), input, end, start, update('¨'), input, update('ï'), input, end]), ['^', 'ê', '¨', 'ï']);
  });

  test('a composition that starts forgets one whose end was not heard', () {
    expect(inputs([start, update('^'), input, start, input]), ['^', null]);
  });
}
