import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:loffice/src/excel/number_format.dart';

/// The cases of a vector file that are not written as the engine does.
/// "date1904" picks the calendar; "bool" says n is a boolean, which TEXT
/// writes as text (the grid writes booleans without their format).
List<String> wrong(String file) {
  final out = <String>[];
  for (final v in (jsonDecode(File('../testdata/formula/$file').readAsStringSync()) as List<Object?>).cast<Map<String, Object?>>()) {
    final locale = v['locale'] == 'fr' ? NumberLocale.fr : NumberLocale.en;
    final format = NumberFormat(v['code']! as String);
    final n = (v['n']! as num).toDouble();
    try {
      final got = v['bool'] == true ? format.formatText(n != 0 ? locale.trueText : locale.falseText).text : format.format(n, locale, date1904: v['date1904'] == true).text;
      if (got != v['want']) out.add('${v['n']} with ${v['code']}: got "$got", want "${v['want']}"');
    } catch (e) {
      out.add('${v['n']} with ${v['code']}: $e');
    }
  }
  return out;
}

void main() {
  // formats.json is written by the Go engine: go test ./formula -run
  // FormatVectors -update. formats-excel.json holds what Excel writes.
  for (final file in ['formats.json', 'formats-excel.json']) {
    test('formats write numbers as the engine does: $file', () => expect(wrong(file), isEmpty));
  }

  test('malformed and very long codes', () {
    String long(String s) => s * (32767 ~/ s.length);
    for (final code in [
      '\u212a\u212a\u212ageneral', '\u0130\u0130am/pm', '"open', '[open', r'\', '_', '*', 'a/', '/0', '0/', 'E+', '[h].', ';;;;;;', //
      long('0'), long('?'), '0.${long('#')}', '0.${long('?')}', '# ${long('?')}/${long('?')}', '#${long(' ')}/0', '?/${long('9')}',
      long('E+'), '0${long('E+0')}', long('/'), long('0/'), long('m '), long('[h]'), long('a/p'), long('@'),
      'h:mm:ss.${long('0')}', '[s].${long('0')}', long(';'), long(','), '0${long('%')}', long(r'\'),
    ]) {
      final f = NumberFormat(code);
      for (final n in [0.0, -1.0, 0.5, 5e-324, 1234567.891, 1e15, 1e308, -1e308]) {
        f.format(n, NumberLocale.en);
        f.format(n, NumberLocale.en, date1904: true);
      }
      f.formatText(long('x'));
    }
  }, timeout: const Timeout(Duration(minutes: 1)));

  test('fractions of huge numbers', () {
    for (final (n, code, want) in [
      (1e20, '#/16', '1600000000000000000000/16'),
      (1e20, '#/##', '100000000000000000000/1'),
      (
        1e300,
        '#/16',
        '16000000000000000840076164083270723979271497297730546478653665848188839327822531132581942001287165824699271101326142050831080371765766889210316674956587311725574195214825212859805283740716609440949903251759532799121297904623482254081194443884482279913268140621120909485409850711555142189847350408642560/16',
      ),
      (
        1e300,
        '#/##',
        '1000000000000000052504760255204420248704468581108159154915854115511802457988908195786371375080447864043704443832883878176942523235360430575644792184786706982848387200926575803737830233794788090059368953234970799945081119038967640880074652742780142494579258788820056842838115669472196386865459400540160/1',
      ),
      (-1e20, '#/16', '-1600000000000000000000/16'),
      // the numerator is past the largest number
      (1e308, '#/16', '###########'),
    ]) {
      expect(NumberFormat(code).format(n, NumberLocale.en).text, want, reason: '$n with $code');
    }
  });

  test('a percentage past the largest number fills the cell', () {
    for (final code in ['# ?/?%', '0%']) {
      for (final n in [1e308, -1e308]) {
        expect(NumberFormat(code).format(n, NumberLocale.en).text, '#' * 11, reason: '$n with $code');
      }
    }
  });

  test('a format with an exponent and a fraction has no denominator', () {
    for (final (code, want) in [('#/#E+0', '0/0E+0'), ('0/16E+0', '0/0E+0')]) {
      expect(NumberFormat(code).format(1.5, NumberLocale.en).text, want, reason: code);
    }
  });

  test('many decimals are those of the binary number', () {
    String write(String code, double n) => NumberFormat(code).format(n, NumberLocale.en).text;
    expect(write('0.0000000000000000000000000', 0.1), '0.1000000000000000055511151');
    expect(write('0.000000000000000000000000', 1.5), '1.500000000000000000000000');
    expect(write('0.000000000000000000000', 1e20), '100000000000000000000.000000000000000000000');
  });

  test('a date past the year 9999 fills the cell', () {
    expect(NumberFormat('dd/mm/yyyy').format(2958465, NumberLocale.fr).text, '31/12/9999');
    expect(NumberFormat('dd/mm/yyyy').format(2958466, NumberLocale.fr).text, '#' * 11);
    expect(NumberFormat('[h]:mm').format(1e300, NumberLocale.fr).text, '#' * 11);
  });

  test('text in the fourth section', () {
    expect(NumberFormat('0;0;0;"<"@">"').formatText('abc').text, '<abc>');
    expect(NumberFormat('0.00').formatText('abc').text, 'abc');
  });

  test('colors of sections', () {
    expect(NumberFormat('0;[Red]-0').format(-1, NumberLocale.en).color, 'red');
  });

  test('serial numbers', () {
    expect(serialOf(2024, 12, 25), 45651);
    expect(civilOf(45651), (2024, 12, 25));
    expect(civilOf(60), (1900, 2, 29));
    expect(weekdayOf(45651), 3);
  });

  test('plain writing', () {
    expect(plain(1e21), '1000000000000000000000');
    expect(plain(1.5e-7), '0.00000015');
    expect(plain(-2.0), '-2');
  });
}
