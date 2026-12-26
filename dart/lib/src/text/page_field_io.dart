/// Whether a field of the page has the focus. Only pages have such fields:
/// elsewhere, tests alone change this.
bool pageFieldFocused = true;

/// Whether what is typed goes to a field the engine made for itself, even with
/// assistive technologies.
bool engineFieldUsed = false;

/// The text being composed in the field that has the focus, where it does not
/// say so itself.
String? pageComposing;

void watchPageComposition() {}

/// Whether what takes back a composition always says what it composes then,
/// as a page does: elsewhere, tests alone change this.
bool pageSaysComposing = false;

/// Whether a click was asked to leave the field its focus.
bool pageFieldKept = false;

void keepPageField() => pageFieldKept = true;
