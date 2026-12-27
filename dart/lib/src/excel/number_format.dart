import 'dart:math' as math;

import 'package:flutter/foundation.dart';

/// How a workbook's user writes numbers and dates.
@immutable
class NumberLocale {
  const NumberLocale({
    required this.decimal,
    required this.group,
    required this.shortMonths,
    required this.months,
    required this.days,
    required this.shortDays,
    required this.trueText,
    required this.falseText,
  });

  final String decimal;
  final String group;
  final List<String> shortMonths;
  final List<String> months;

  /// The days of the week, Sunday first.
  final List<String> days;
  final List<String> shortDays;
  final String trueText;
  final String falseText;

  bool get french => decimal == ',';

  static const fr = NumberLocale(
    decimal: ',',
    group: '\u202f',
    shortMonths: ['janv.', 'févr.', 'mars', 'avr.', 'mai', 'juin', 'juil.', 'août', 'sept.', 'oct.', 'nov.', 'déc.'],
    months: ['janvier', 'février', 'mars', 'avril', 'mai', 'juin', 'juillet', 'août', 'septembre', 'octobre', 'novembre', 'décembre'],
    days: ['dimanche', 'lundi', 'mardi', 'mercredi', 'jeudi', 'vendredi', 'samedi'],
    shortDays: ['dim.', 'lun.', 'mar.', 'mer.', 'jeu.', 'ven.', 'sam.'],
    trueText: 'VRAI',
    falseText: 'FAUX',
  );

  static const en = NumberLocale(
    decimal: '.',
    group: ',',
    shortMonths: ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'],
    months: ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'],
    days: ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'],
    shortDays: ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'],
    trueText: 'TRUE',
    falseText: 'FALSE',
  );
}

/// A number written by a format, in the color its section asks for.
@immutable
class Formatted {
  const Formatted(this.text, [this.color]);

  final String text;

  /// A color name of the format: "red", "blue", "color10"…
  final String? color;
}

enum _Kind { literal, digit, decimal, exp, slash, date, text, general }

class _Token {
  _Token(this.kind, [this.text = '', this.part = '']);

  final _Kind kind;
  String text;

  /// Which part a digit writes: i integer, f decimals, e exponent, n
  /// numerator, d denominator; D marks a fixed denominator.
  String part;
}

class _Section {
  final tokens = <_Token>[];
  String? color;
  String cond = '';
  double condValue = 0;
  var date = false;

  /// Whether it holds [h], [m] or [s].
  var elapsed = false;
  var text = false;
  var hasDigit = false;
  var general = false;
  var percent = 0;
  var scale = 0;
  var thousands = false;
  var exp = false;
  var fraction = false;
  var intDigits = 0;
  var fracDigits = 0;
  var denominator = 0.0;
  var secDigits = 0;
  var ampm = false;

  bool get lastDigit => tokens.isNotEmpty && tokens.last.kind == _Kind.digit;

  bool get lastSeconds {
    for (var i = tokens.length - 1; i >= 0; i--) {
      final t = tokens[i];
      if (t.kind == _Kind.date) return t.text.startsWith('s') || t.text == '[s]' || t.text == '[ss]';
      if (t.kind != _Kind.literal) return false;
    }
    return false;
  }

  String placeholders(String part) => [
    for (final t in tokens)
      if (t.kind == _Kind.digit && t.part == part) t.text,
  ].join();
}

const _colors = ['black', 'blue', 'cyan', 'green', 'magenta', 'red', 'white', 'yellow'];

/// A number format code read: "0.00", "#,##0 €;[Red]-#,##0 €",
/// "dd/mm/yyyy". Its separators are those of the file: "." for decimals,
/// "," for thousands.
class NumberFormat {
  NumberFormat._(this._sections);

  factory NumberFormat(String code) {
    final cached = _cache[code];
    if (cached != null) return cached;
    final sections = [for (final s in _split(code).take(4)) _parse(s)];
    final f = NumberFormat._(sections.isEmpty ? [_general] : sections);
    if (_cache.length > 512) _cache.clear();
    return _cache[code] = f;
  }

  static final _cache = <String, NumberFormat>{};

  static final _general = _Section()
    ..general = true
    ..tokens.add(_Token(_Kind.general));

  /// The most decimals of seconds read in a code.
  static const _maxSecDigits = 9;

  /// The most characters a cell holds.
  static const _maxText = 32767;

  final List<_Section> _sections;

  /// Whether the format writes dates or times.
  bool get isDate => _sections.first.date;

  /// Whether the format writes numbers as percentages.
  bool get isPercent => _sections.first.percent > 0;

  static List<String> _split(String code) {
    final out = <String>[];
    var start = 0;
    for (var i = 0; i < code.length; i++) {
      switch (code[i]) {
        case '"':
          final j = code.indexOf('"', i + 1);
          i = j < 0 ? code.length : j;
        case r'\' || '_' || '*':
          i++;
        case '[':
          final j = code.indexOf(']', i);
          if (j >= 0) i = j;
        case ';':
          out.add(code.substring(start, i));
          start = i + 1;
      }
    }
    return out..add(code.substring(math.min(start, code.length)));
  }

  static _Section _parse(String code) {
    final s = _Section();
    void lit(String t) => s.tokens.add(_Token(_Kind.literal, t));
    // compared in place: lowering a whole code can change its length
    bool starts(String word, int i) => i + word.length <= code.length && code.substring(i, i + word.length).toLowerCase() == word;
    // the length of the character at i: two units past the BMP
    int width(int i) => i + 1 < code.length && code.codeUnitAt(i) & 0xFC00 == 0xD800 ? 2 : 1;
    var i = 0;
    while (i < code.length) {
      final c = code[i];
      final lc = c.toLowerCase();
      if (c == '"') {
        final j = code.indexOf('"', i + 1);
        if (j < 0) {
          lit(code.substring(i + 1));
          break;
        }
        lit(code.substring(i + 1, j));
        i = j + 1;
      } else if (c == r'\' && i + 1 < code.length) {
        final n = width(i + 1);
        lit(code.substring(i + 1, i + 1 + n));
        i += 1 + n;
      } else if (c == '_' && i + 1 < code.length) {
        lit(' ');
        i += 1 + width(i + 1);
      } else if (c == '*' && i + 1 < code.length) {
        i += 1 + width(i + 1);
      } else if (c == '[') {
        final j = code.indexOf(']', i);
        if (j < 0) break;
        _bracket(s, code.substring(i + 1, j), lit);
        i = j + 1;
      } else if (starts('general', i)) {
        s.general = true;
        s.tokens.add(_Token(_Kind.general));
        i += 7;
      } else if (c == '0' || c == '#' || c == '?') {
        s.hasDigit = true;
        s.tokens.add(_Token(_Kind.digit, c));
        i++;
      } else if (c == '.') {
        if (s.lastSeconds) {
          var n = 0;
          while (i + 1 + n < code.length && code[i + 1 + n] == '0') {
            n++;
          }
          if (n > 0) {
            s.secDigits = math.min(n, _maxSecDigits);
            s.tokens.add(_Token(_Kind.date, '.${'0' * n}'));
            i += 1 + n;
            continue;
          }
        }
        s.tokens.add(_Token(_Kind.decimal));
        i++;
      } else if (c == ',') {
        final next = i + 1 < code.length ? code[i + 1] : '';
        if (s.lastDigit && (next == '0' || next == '#' || next == '?')) {
          s.thousands = true;
        } else if (s.lastDigit || s.scale > 0 && i > 0 && code[i - 1] == ',') {
          s.scale++;
        } else {
          lit(',');
        }
        i++;
      } else if (c == '%') {
        s.percent++;
        lit('%');
        i++;
      } else if ((c == 'E' || c == 'e') && i + 1 < code.length && (code[i + 1] == '+' || code[i + 1] == '-') && s.hasDigit) {
        s.exp = true;
        s.tokens.add(_Token(_Kind.exp, code.substring(i, i + 2)));
        i += 2;
      } else if (c == '/' && s.lastDigit) {
        s.fraction = true;
        s.tokens.add(_Token(_Kind.slash));
        i++;
        var j = i;
        while (j < code.length && (code.codeUnitAt(j) >= 0x31 && code.codeUnitAt(j) <= 0x39 || j > i && code[j] == '0')) {
          j++;
        }
        if (j > i) {
          // capped as the engine reads it
          s.denominator = math.min(double.parse(code.substring(i, j)), 9223372036854775807.0);
          s.tokens.add(_Token(_Kind.literal, code.substring(i, j), 'D'));
          i = j;
        }
      } else if (c == '@') {
        s.text = true;
        s.tokens.add(_Token(_Kind.text));
        i++;
      } else if (starts('am/pm', i)) {
        s.ampm = s.date = true;
        s.tokens.add(_Token(_Kind.date, 'AM/PM'));
        i += 5;
      } else if (starts('a/p', i)) {
        s.ampm = s.date = true;
        // A/P or a/p: written in the case of the code
        s.tokens.add(_Token(_Kind.date, code.substring(i, i + 3)));
        i += 3;
      } else if ('ymdhse'.contains(lc) && !(lc == 'e' && !s.date)) {
        var j = i;
        while (j < code.length && code[j].toLowerCase() == lc) {
          j++;
        }
        s.date = true;
        s.tokens.add(_Token(_Kind.date, code.substring(i, j).toLowerCase()));
        i = j;
      } else {
        final n = width(i);
        s.tokens.add(_Token(_Kind.literal, code.substring(i, i + n), c == '/' ? 's' : ''));
        i += n;
      }
    }
    _looseFraction(s);
    _parts(s);
    return s;
  }

  /// Makes a fraction of a section that has literals between the numerator
  /// and its slash: #\:#=/=#.
  static void _looseFraction(_Section s) {
    if (s.fraction || s.date || s.tokens.any((t) => t.kind == _Kind.decimal || t.kind == _Kind.exp)) return;
    var slash = -1;
    var digit = false;
    for (var i = 0; i < s.tokens.length; i++) {
      final t = s.tokens[i];
      if (t.kind == _Kind.digit) {
        if (slash >= 0) {
          s.tokens[slash] = _Token(_Kind.slash);
          s.fraction = true;
          return;
        }
        digit = true;
      } else if (t.part == 's' && digit) {
        slash = i;
      } else if (slash >= 0 && t.text.contains(RegExp('[1-9]'))) {
        return;
      }
    }
  }

  static void _bracket(_Section s, String b, void Function(String) lit) {
    final lower = b.toLowerCase();
    if (b.startsWith(r'$')) {
      final sym = b.substring(1).split('-').first;
      if (sym.isNotEmpty) lit(sym);
    } else if (const ['h', 'hh', 'm', 'mm', 's', 'ss'].contains(lower)) {
      s.date = s.elapsed = true;
      s.tokens.add(_Token(_Kind.date, '[$lower]'));
    } else if (b.isNotEmpty && '<>='.contains(b[0])) {
      var op = b[0];
      if (b.length > 1 && '<>='.contains(b[1])) op = b.substring(0, 2);
      final v = double.tryParse(b.substring(op.length).trim());
      if (v != null) {
        s.cond = op;
        s.condValue = v;
      }
    } else if (lower.startsWith('color') || _colors.contains(lower)) {
      s.color = lower;
    }
  }

  static void _parts(_Section s) {
    var part = 'i';
    for (final t in s.tokens) {
      switch (t.kind) {
        case _Kind.decimal:
          if (part == 'i') part = 'f';
        case _Kind.exp:
          part = 'e';
        case _Kind.slash:
          part = 'd';
        case _Kind.digit:
          t.part = part;
        default:
      }
    }
    if (s.fraction) {
      final slash = s.tokens.indexWhere((t) => t.kind == _Kind.slash);
      // the last digits before the slash are the numerator; an integer part
      // is separated from them by something else
      var i = slash - 1;
      while (i >= 0 && s.tokens[i].kind == _Kind.literal) {
        i--;
      }
      for (; i >= 0 && s.tokens[i].kind == _Kind.digit; i--) {
        s.tokens[i].part = 'n';
      }
    }
    for (final t in s.tokens) {
      if (t.kind == _Kind.digit && t.part == 'i') s.intDigits++;
      if (t.kind == _Kind.digit && t.part == 'f') s.fracDigits++;
    }
    for (var i = 0; i < s.tokens.length; i++) {
      final t = s.tokens[i];
      if (t.kind != _Kind.date || !t.text.startsWith('m') || t.text.length > 2) continue;
      final prev = _near(s, i, -1), next = _near(s, i, 1);
      final afterSeconds = s.elapsed && (prev.startsWith('s') || prev.startsWith('[s'));
      if (afterSeconds || prev.startsWith('h') || prev.startsWith('[h') || next.startsWith('s') || next.startsWith('[s')) {
        t.text = t.text.toUpperCase();
      }
    }
  }

  static String _near(_Section s, int i, int step) {
    for (var j = i + step; j >= 0 && j < s.tokens.length; j += step) {
      final t = s.tokens[j];
      if (t.kind == _Kind.date && !t.text.startsWith('.')) return t.text;
    }
    return '';
  }

  (_Section, bool) _section(double n) {
    final s = _sections;
    if (s[0].cond.isNotEmpty || s.length > 1 && s[1].cond.isNotEmpty) {
      for (final sec in s.take(2)) {
        if (sec.cond.isNotEmpty && _cmp(sec.cond, n.compareTo(sec.condValue))) return (sec, false);
      }
      for (final sec in s.take(3)) {
        if (sec.cond.isEmpty && !sec.text) return (sec, false);
      }
      // a number that misses the condition of the only section is written
      // in General format
      return (s.length == 1 ? _general : s[0], false);
    }
    if (n < 0 && s.length > 1 && !s[1].text) return (s[1], true);
    if (n == 0 && s.length > 2 && !s[2].text) return (s[2], false);
    return (s[0], false);
  }

  static bool _cmp(String op, int r) => switch (op) {
    '=' => r == 0,
    '<>' => r != 0,
    '<' => r < 0,
    '>' => r > 0,
    '<=' => r <= 0,
    _ => r >= 0,
  };

  /// Writes a number.
  Formatted format(double n, NumberLocale l, {bool date1904 = false}) {
    final (s, unsigned) = _section(n);
    if (unsigned) n = n.abs();
    if (s.general || s.text && !s.hasDigit) {
      final out = generalText(n, l);
      return Formatted(
        [
          for (final t in s.tokens)
            if (t.kind == _Kind.general || t.kind == _Kind.text) out else if (t.kind == _Kind.literal) t.text,
        ].join(),
        s.color,
      );
    }
    if (s.date) {
      if (n >= 0) return Formatted(_date(n, s, l, date1904), s.color);
      if (!date1904) return Formatted(_hashes, s.color);
      // the 1904 system writes negative times with a sign
      final out = _date(-n, s, l, date1904);
      return Formatted((-n * _unitsPerDay(s)).roundToDouble() != 0 && out != _hashes ? '-$out' : out, s.color);
    }
    return Formatted(_number(n, s, l, _sections.length == 1 || identical(s, _sections.first) && n >= 0), s.color);
  }

  /// Writes text: in the fourth section, or the first when it holds @.
  Formatted formatText(String text) {
    final _Section s;
    if (_sections.length == 4) {
      s = _sections[3];
    } else if (_sections.first.text) {
      s = _sections.first;
    } else {
      return Formatted(text);
    }
    final b = StringBuffer();
    for (final t in s.tokens) {
      // a text longer than a cell holds is refused: stop building it
      if (b.length > 3 * _maxText) break;
      if (t.kind == _Kind.text) b.write(text);
      if (t.kind == _Kind.literal) b.write(t.text);
    }
    return Formatted(b.toString(), s.color);
  }

  /// What a cell shows for a value its format cannot write.
  static final _hashes = '#' * 11;

  String _number(double n, _Section s, NumberLocale l, bool signed) {
    // in scientific notation, % does not multiply nor commas divide
    if (!s.exp) {
      for (var i = 0; i < s.percent; i++) {
        n *= 100;
      }
      for (var i = 0; i < s.scale; i++) {
        n /= 1000;
      }
    }
    // past the largest number: the grid fills the cell
    if (!n.isFinite) return _hashes;
    var neg = n < 0 && signed;
    n = n.abs();
    var intStr = '', fracStr = '', expStr = '';
    // doubles: a whole number of the web has no more bits
    var num = 0.0, den = 0.0;
    if (s.exp) {
      (intStr, fracStr, expStr) = _scientific(n, math.max(s.intDigits, 1), s.fracDigits);
    } else if (s.fraction) {
      final (whole, a, b) = _fraction(n, s);
      // past the largest number
      if (!a.isFinite) return _hashes;
      num = a;
      den = b;
      if (whole > 0) intStr = fixed(whole, 0);
    } else {
      final r = fixed(roundDigits(n, s.fracDigits, (x) => x.roundToDouble()), s.fracDigits);
      final dot = r.indexOf('.');
      intStr = dot < 0 ? r : r.substring(0, dot);
      fracStr = dot < 0 ? '' : r.substring(dot + 1);
    }
    // scientific notation writes zero with all its integer digits
    if (!s.exp) intStr = intStr.replaceFirst(RegExp('^0+'), '');
    if (neg && '$intStr$fracStr'.replaceAll('0', '').isEmpty && num == 0) neg = false;
    // a fraction of zero writes 0, unless # leaves it to a numerator that
    // shows it
    if (s.fraction && intStr.isEmpty && num == 0 && s.intDigits > 0 && (!s.placeholders('n').contains('0') || !s.placeholders('i').endsWith('#'))) {
      intStr = '0';
    }

    final ints = _integer(s, intStr, l);
    final (from, to, spaces) = _fractionGap(s, ints, num);
    final fracPH = s.placeholders('f'), expPH = s.placeholders('e');
    // decimals before this one are written even when "#" or "?"
    final significant = fracStr.replaceFirst(RegExp(r'0+$'), '').length;
    final b = StringBuffer();
    if (neg) b.write('-');
    var fi = 0, ii = 0;
    var expSign = '';
    final done = <String>{};
    for (var i = 0; i < s.tokens.length; i++) {
      final t = s.tokens[i];
      if (i >= from && i <= to) {
        if (spaces) b.write(' ' * (t.kind == _Kind.literal ? t.text.runes.length : 1));
        continue;
      }
      switch (t.kind) {
        case _Kind.literal:
          b.write(t.part == 'D' ? fixed(den, 0) : t.text);
        case _Kind.decimal:
          b.write(l.decimal);
        case _Kind.slash:
          b.write('/');
        case _Kind.exp:
          b.write(t.text[0]);
          if (expStr.startsWith('-')) {
            expSign = '-';
          } else if (t.text[1] == '+') {
            expSign = '+';
          }
          // the sign goes right before the digits of the exponent
          if (expPH.isEmpty) b.write(expSign);
        case _Kind.digit:
          switch (t.part) {
            case 'i':
              b.write(ints[ii++]);
            case 'f':
              b.write(_decimal(fracPH[fi], fracStr, fi, significant));
              fi++;
            default:
              if (!done.add(t.part)) continue;
              switch (t.part) {
                case 'e':
                  b.write('$expSign${_pad(expStr.replaceFirst('-', ''), expPH, left: true)}');
                case 'n':
                  b.write(_pad(fixed(num, 0), s.placeholders('n'), left: true));
                case 'd':
                  b.write(_pad(fixed(den, 0), s.placeholders('d'), left: false));
              }
          }
        default:
      }
    }
    return b.toString();
  }

  /// The tokens from..to of a fraction with an integer part that are not
  /// written, and whether spaces stand for them: all of the fraction of a
  /// whole number, or what separates an integer part that writes no digit
  /// from the numerator. "?" asks for the spaces.
  static (int, int, bool) _fractionGap(_Section s, List<String> ints, double num) {
    if (!s.fraction || s.intDigits == 0) return (0, -1, false);
    var lastInt = -1, firstNum = -1, lastDen = -1;
    for (var i = 0; i < s.tokens.length; i++) {
      final t = s.tokens[i];
      final digit = t.kind == _Kind.digit;
      if (digit && t.part == 'i') {
        lastInt = i;
      } else if (digit && t.part == 'n' && firstNum < 0) {
        firstNum = i;
      } else if (digit && t.part == 'd' || t.part == 'D') {
        lastDen = i;
      }
    }
    final numPH = s.placeholders('n');
    final spaces = '${s.placeholders('i')}$numPH'.contains('?');
    if (num == 0 && !numPH.contains('0')) return (lastInt + 1, lastDen, spaces || s.placeholders('d').contains('?'));
    if (!ints.any((o) => o.contains(RegExp('[0-9]')))) return (lastInt + 1, firstNum - 1, spaces);
    return (0, -1, false);
  }

  /// What each placeholder of the integer part writes: its digit, padding
  /// for a digit the number does not have, and for the first one the digits
  /// beyond the placeholders too. Thousands are grouped among what all of
  /// them write.
  List<String> _integer(_Section s, String digits, NumberLocale l) {
    final ph = s.placeholders('i');
    final k = ph.length;
    final out = List.filled(k, '');
    for (var j = 0; j < k; j++) {
      final pos = digits.length - (k - j);
      if (j == 0 && pos > 0) {
        out[j] = digits.substring(0, pos + 1);
      } else if (pos >= 0) {
        out[j] = digits[pos];
      } else if (ph[j] == '0') {
        out[j] = '0';
      } else if (ph[j] == '?') {
        out[j] = ' ';
      }
    }
    if (!s.thousands) return out;
    // the digits and the padding written, counted from the right; a
    // separator that falls in the padding is a space
    final count = out.fold(0, (n, o) => n + o.length);
    var seen = 0;
    for (var j = 0; j < k; j++) {
      final b = StringBuffer();
      for (final ch in out[j].split('')) {
        b.write(ch);
        seen++;
        final left = count - seen;
        if (left > 0 && left % 3 == 0) b.write(ch == ' ' ? ' ' : l.group);
      }
      out[j] = b.toString();
    }
    return out;
  }

  /// What a placeholder of the decimals writes for the i-th: "#" and "?"
  /// leave out the zeros that end the decimals, "?" as spaces.
  static String _decimal(String ph, String digits, int i, int significant) {
    if (ph == '0' || i < significant) return i < digits.length ? digits[i] : '0';
    return ph == '?' ? ' ' : '';
  }

  /// Pads digits to their placeholders: "0" with zeros, "?" with spaces,
  /// "#" with nothing. The padding is on the left, except the spaces of a
  /// denominator ([left] false), which follow it.
  static String _pad(String digits, String ph, {required bool left}) {
    final before = StringBuffer(), after = StringBuffer();
    for (var i = 0; i < ph.length - digits.length; i++) {
      var c = ph[i];
      var out = before;
      if (!left) {
        c = ph[digits.length + i];
        if (c == '?') out = after;
      }
      if (c == '0') out.write('0');
      if (c == '?') out.write(' ');
    }
    return '$before$digits$after';
  }

  static (String, String, String) _scientific(double n, int intDigits, int fracDigits) {
    if (n == 0) return ('0' * intDigits, '0' * fracDigits, '0');
    var exp = (math.log(n) / math.ln10).floor();
    // engineering notation: ##0.0E+0 keeps exponents multiple of 3
    if (intDigits > 1) {
      exp -= ((exp % intDigits) + intDigits) % intDigits;
    } else {
      exp -= intDigits - 1;
    }
    // 10.0: a power of a whole number overflows
    String mantissa() => fixed(roundDigits(n / math.pow(10.0, exp), fracDigits, (x) => x.roundToDouble()), fracDigits);
    var r = mantissa();
    if (double.parse(r) >= math.pow(10.0, intDigits)) {
      exp += math.max(intDigits, 1);
      r = mantissa();
    }
    final dot = r.indexOf('.');
    return (dot < 0 ? r : r.substring(0, dot), dot < 0 ? '' : r.substring(dot + 1), '$exp');
  }

  /// [n] as a whole number and a fraction whose denominator has as many
  /// digits as the format gives it, or the one it fixes.
  static (double, double, double) _fraction(double n, _Section s) {
    var whole = 0.0;
    if (s.intDigits > 0) {
      whole = n.floorToDouble();
      n -= whole;
    }
    if (s.denominator > 0) {
      final d = s.denominator;
      final num = (n * d).roundToDouble();
      if (s.intDigits > 0 && num == d) return (whole + 1, 0, d);
      return (whole, num, d);
    }
    final digits = s.placeholders('d').length;
    // Excel reads denominators of 5 digits at most
    final limit = math.pow(10, math.min(math.max(digits, 1), 5)).toInt() - 1;
    var bestN = 0.0, bestD = 1.0;
    var bestErr = double.infinity;
    for (var d = 1; d <= limit; d++) {
      final num = (n * d).roundToDouble();
      final e = (n - num / d).abs();
      if (e < bestErr - 1e-12) {
        bestN = num;
        bestD = d.toDouble();
        bestErr = e;
      }
    }
    if (s.intDigits > 0 && bestN == bestD) return (whole + 1, 0, 1);
    return (whole, bestN, bestD);
  }

  /// How many of the smallest unit of time shown make a day: the second, or
  /// its decimals.
  static double _unitsPerDay(_Section s) => 86400 * math.pow(10.0, s.secDigits).toDouble();

  String _date(double n, _Section s, NumberLocale l, bool date1904) {
    // counted in whole units of the precision shown, so that no float error
    // drops a second
    final unit = _unitsPerDay(s);
    final total = (n * unit).roundToDouble();
    if (!total.isFinite) return _hashes;
    final inDay = total.remainder(unit);
    final days = (total - inDay) / unit;
    // past 31/12/9999 the grid of Excel fills the cell, where TEXT refuses
    // the number
    if (days > (date1904 ? 2957003 : 2958465)) return _hashes;
    final day = civilOf(days, date1904: date1904);
    final w = weekdayOf(days, date1904: date1904);
    final perSec = unit ~/ 86400;
    final secs = inDay.toInt() ~/ perSec;
    final h = secs ~/ 3600;
    final mi = secs ~/ 60 % 60;
    final sec = secs % 60;
    // in all, for [h] [m] [s]
    final hours = (total / (3600.0 * perSec)).floorToDouble();
    final minutes = (total / (60.0 * perSec)).floorToDouble();
    final seconds = (total / perSec).floorToDouble();
    // after [h], h shows the same hours in all; so does s after [s]
    var allHours = false, allSeconds = false;
    String two(int v) => v.toString().padLeft(2, '0');
    // a count of hours, minutes or seconds, on two digits when its code has
    // two letters
    String count(double v, int width) => fixed(v, 0).padLeft(width > 1 ? 2 : 1, '0');
    final b = StringBuffer();
    for (final t in s.tokens) {
      switch (t.kind) {
        case _Kind.literal:
          b.write(t.text);
        case _Kind.decimal:
          b.write(l.decimal);
        case _Kind.digit:
          b.write(t.text);
        case _Kind.date:
          final x = t.text;
          if (x == 'y' || x == 'yy') {
            b.write(two(day.$1 % 100));
          } else if (x.startsWith('yyy') || x.startsWith('e')) {
            b.write(day.$1);
          } else if (x == 'm') {
            b.write(day.$2);
          } else if (x == 'mm') {
            b.write(two(day.$2));
          } else if (x == 'mmm') {
            b.write(l.shortMonths[day.$2 - 1]);
          } else if (x == 'mmmmm') {
            b.write(l.months[day.$2 - 1][0].toUpperCase());
          } else if (x.startsWith('mmmm')) {
            b.write(l.months[day.$2 - 1]);
          } else if (x == 'd') {
            b.write(day.$3);
          } else if (x == 'dd') {
            b.write(two(day.$3));
          } else if (x == 'ddd') {
            b.write(l.shortDays[w]);
          } else if (x.startsWith('dddd')) {
            b.write(l.days[w]);
          } else if (x == 'h' || x == 'hh') {
            if (allHours) {
              b.write(count(hours, x.length));
              continue;
            }
            var hh = h;
            if (s.ampm) {
              hh = h % 12;
              if (hh == 0) hh = 12;
            }
            b.write(x == 'h' ? '$hh' : two(hh));
          } else if (x.startsWith('hh')) {
            b.write(two(h));
          } else if (x == 'M') {
            b.write(mi);
          } else if (x.startsWith('MM')) {
            b.write(two(mi));
          } else if (x == 's' || x == 'ss') {
            b.write(allSeconds ? count(seconds, x.length) : (x == 's' ? '$sec' : two(sec)));
          } else if (x.startsWith('ss')) {
            b.write(two(sec));
          } else if (x == '[h]' || x == '[hh]') {
            allHours = true;
            b.write(count(hours, x.length - 2));
          } else if (x == '[m]' || x == '[mm]') {
            b.write(count(minutes, x.length - 2));
          } else if (x == '[s]' || x == '[ss]') {
            allSeconds = true;
            b.write(count(seconds, x.length - 2));
          } else if (x == 'AM/PM') {
            b.write(h < 12 ? 'AM' : 'PM');
          } else if (x.toUpperCase() == 'A/P') {
            b.write(h < 12 ? x[0] : x[2]);
          } else if (x.startsWith('.')) {
            b.write('${l.decimal}${(inDay.toInt() % perSec).toString().padLeft(s.secDigits, '0')}');
          }
        default:
      }
    }
    return b.toString();
  }
}

/// A number written as General does, as Excel turns it into text: 15
/// significant digits, in exponent notation past them or below 1E-9.
String generalText(double n, NumberLocale l, {int digits = 15}) {
  if (n == 0) return '0';
  final e = n.toStringAsExponential(digits - 1);
  var mant = e.substring(0, e.indexOf('e'));
  var exp = int.parse(e.substring(e.indexOf('e') + 1));
  if (exp >= 15 || exp < -9) {
    if (mant.contains('.')) mant = mant.replaceFirst(RegExp(r'0+$'), '').replaceFirst(RegExp(r'\.$'), '');
    final sign = exp < 0 ? '-' : '+';
    exp = exp.abs();
    return '${mant.replaceFirst('.', l.decimal)}E$sign${exp.toString().padLeft(2, '0')}';
  }
  return plain(double.parse(e)).replaceFirst('.', l.decimal);
}

/// The shortest decimal writing of a number, never in exponent notation.
String plain(double n) {
  final s = n.toString();
  final e = s.indexOf('e');
  if (e < 0) return s.endsWith('.0') ? s.substring(0, s.length - 2) : s;
  final neg = s.startsWith('-');
  final mant = s.substring(neg ? 1 : 0, e);
  final exp = int.parse(s.substring(e + 1));
  final dot = mant.indexOf('.');
  var digits = mant.replaceFirst('.', '');
  var point = (dot < 0 ? mant.length : dot) + exp;
  if (point <= 0) {
    digits = '${'0' * -point}$digits';
    point = 0;
  }
  if (point >= digits.length) digits = digits.padRight(point, '0');
  var out = point == 0 ? '0.$digits' : '${digits.substring(0, point)}.${digits.substring(point)}';
  if (out.endsWith('.')) out = out.substring(0, out.length - 1);
  return neg ? '-$out' : out;
}

/// [n] with [d] decimals, never in exponent notation.
String fixed(double n, int d) {
  if (!n.isFinite) return plain(n);
  if (d <= 20 && n.abs() < 1e21) return n.toStringAsFixed(d);
  // toStringAsFixed stops there: written from the bits. No number has more
  // than 1074 decimals.
  final places = math.min(d, 1074);
  final bytes = ByteData(8)..setFloat64(0, n.abs());
  final high = bytes.getUint32(0);
  final exp = high >> 20;
  var mantissa = (BigInt.from(high & 0xFFFFF) << 32) | BigInt.from(bytes.getUint32(4));
  if (exp > 0) mantissa |= BigInt.one << 52;
  final shift = math.max(exp, 1) - 1075;
  var units = mantissa * BigInt.from(10).pow(places);
  if (shift >= 0) {
    units <<= shift;
  } else {
    final rest = units - ((units >> -shift) << -shift), half = BigInt.one << (-shift - 1);
    units >>= -shift;
    if (rest > half || rest == half && units.isOdd) units += BigInt.one;
  }
  var out = units.toString().padLeft(places + 1, '0');
  if (d > 0) out = '${out.substring(0, out.length - places)}.${out.substring(out.length - places)}${'0' * (d - places)}';
  return n.isNegative ? '-$out' : out;
}

/// [n] rounded by [f] to [d] decimals, on the number as Excel shows it:
/// 15 significant digits, so that 2.675 rounds up. [n] is cut to them before
/// it is scaled, or the product could round its last one twice.
double roundDigits(double n, int d, double Function(double) f) {
  if (d > 15 || n == 0) return n;
  final p = math.pow(10, d).toDouble();
  return f(_digits15(_digits15(n) * p)) / p;
}

double _digits15(double n) => double.parse(n.toStringAsExponential(14));

/// The year, month and day a serial number falls on, the 29th of February
/// 1900 of Excel included.
(int, int, int) civilOf(double serial, {bool date1904 = false}) {
  final days = serial.floor();
  final DateTime t;
  if (date1904) {
    t = DateTime.utc(1904, 1, 1 + days);
  } else if (days == 60) {
    return (1900, 2, 29);
  } else if (days == 0) {
    return (1900, 1, 0);
  } else if (days < 60) {
    t = DateTime.utc(1899, 12, 31 + days);
  } else {
    t = DateTime.utc(1899, 12, 30 + days);
  }
  return (t.year, t.month, t.day);
}

/// The day of the week of a serial number, 0 for Sunday.
int weekdayOf(double serial, {bool date1904 = false}) {
  var d = serial.floor();
  if (date1904) {
    d += 1462;
  } else if (d < 60) {
    // before the 29th of February 1900 that Excel counts
    d--;
  }
  return ((d - 1) % 7 + 7) % 7;
}

/// The serial number of a day.
double serialOf(int y, int m, int d, {bool date1904 = false}) {
  final t = DateTime.utc(y, m, d);
  if (date1904) return t.difference(DateTime.utc(1904)).inDays.toDouble();
  var days = t.difference(DateTime.utc(1899, 12, 30)).inDays;
  if (days < 61) days--;
  return days.toDouble();
}
