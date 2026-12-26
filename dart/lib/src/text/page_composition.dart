/// What the events of a page tell of what it composes.
class PageComposition {
  /// The events to give to [heard].
  static const events = ['compositionstart', 'compositionupdate', 'compositionend', 'input'];

  /// The text the last input of a field was composing, null when it was not.
  String? composing;

  /// The text of the composition under way.
  String? _underWay;

  /// An event of [type], carrying [data].
  void heard(String type, String? data) {
    switch (type) {
      case 'compositionstart' || 'compositionend':
        _underWay = null;
      case 'compositionupdate':
        _underWay = data;
      case 'input':
        composing = _underWay;
    }
  }
}
