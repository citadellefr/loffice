# Changelog

## 1.1.1 — 2026-12-03

- Requires trame v0.6.0 (Go module and Dart package, `ref: v0.6.0`) instead of
  v0.5.0 and v0.5.1, so an application that also uses trame v0.6.0 no longer
  needs a `dependency_overrides` entry.
- No change to the L'Office API.

## 1.1.0 — 2026-11-13

- New widget `DocPreview({required Tree tree, required DocKind kind, MediaFetcher? media, Key? key})`
  and enum `DocKind { word, deck, book }`, both exported by `loffice.dart`. It
  draws a still picture of a document from its trame `Tree` (the snapshot a
  `DocSession` loads), with no session: the first page of a Word document, the
  first slide of a PowerPoint deck, or the first printed page of an Excel
  workbook (its first visible sheet, as it prints, bounded by the used area).
  The picture is as wide as the room the widget is given, the page's ratio
  kept (give it a bounded width; its height follows). It has no cursor,
  selection or interaction and never changes the tree. `media`, when given,
  fetches the pictures of a Word or PowerPoint document; a picture not loaded
  yet, or without `media`, leaves its place blank. A tree without a page or a
  slide, or an empty one, is a blank page (Letter for `word`, the deck's size
  for `deck`, A4 for `book`).
- No change to the existing API.

## 1.0.0 — 2026-11-11

First stable release. L'Office opens, edits and saves `.docx`, `.xlsx` and
`.pptx` files (and their macro-enabled, template and slide show variants) and
reads Excel 97 to 2003 workbooks. Not supported: `.doc`, `.ppt`, `.xlsb` and
OpenDocument files; the Excel 2016 charts (chartex) are read-only.

- Word fields can be updated and inserted: F9 (or "Mettre à jour les champs"
  in the References tab and the context menu) rewrites the tables of contents,
  the SEQ numbers, the REF texts and the DATE and TIME fields of the selection
  or the document, as a tracked change when tracking is on; a table of
  contents (`TOC \o "1-3" \h`) and a date can be inserted. The docx writer
  writes the TOC, SEQ, REF and PAGEREF fields and the bookmarks a client
  creates, with the TOC 1 to 3 styles.
- The PowerPoint slide show plays the animations of a slide: a click, the
  right arrow or the space bar plays the next step (the effect that starts at
  the click with those that go with it or after it, in their delays) before
  going on to the next slide, and going back takes the last step back first.
  A shape that comes in is hidden until its effect. Appear, Fade, Fly in from
  the four edges, Zoom, Wipe, Disappear, Fade out, Pulse and Spin are drawn;
  any other preset fades. The presenter view shows the steps left.
- The Dart Word, PowerPoint and Excel editors take an `AiParticipant? ai`: the
  AI's cursor is labelled with its name, and what it edited lately is lit a
  few seconds in PowerPoint and Excel; a host that provides or changes `ai`
  after the editor is open is followed. Word's revisions pane groups the
  changes of one AI batch with its comment.
- `formula` no longer refuses explicit ranges larger than its memory bound
  when their sheet holds few cells: `SUM(A1:D1048576)`, `A1:D1048576+1`,
  SUMPRODUCT, SUMIFS, COUNTIFS, AGGREGATE and the functions of two ranges
  (CORREL, SUMXMY2…) read only the rows the sheet fills. An area at least half
  filled is read up to 4194304 cells, so VLOOKUP on `A:D` of 300000 rows finds
  its value. `#NUM!` stays for arrays made from a size (MUNIT, SEQUENCE), for
  a function that needs every cell of such a range as an array (TRANSPOSE,
  SORT), and for arrays of more than 4194304 cells (`A1:XFD1048576*1`).
- `formula`: SUMIFS, AVERAGEIFS, MINIFS and MAXIFS over whole columns or rows
  of two sheets of different sizes no longer crash.

## 0.13.0 — 2026-11-11

- The animations of a slide are modeled: the `animations` attribute of the
  slide node, the effects in the order they play (shape, class, preset,
  trigger, delay, duration, paragraphs), as the transition is. The timing is
  rewritten only when the list changes; an effect the writer does not make
  (emphasis, paths, other presets) is kept as it is, and can be moved and
  deleted. `Check` refuses effects on shapes that are not on the slide and
  values out of bounds. Deleting a shape takes its effects out of the list as
  deleting them does: the effect that follows the one that started a group
  or a step starts it, a sequence that began by itself keeps the click of the
  next group, and the steps after a deleted one start as soon as those
  before them end.
- PowerPoint: an Animations tab opens a pane listing the effects of the slide
  in order, adding an entrance or an exit to the selected shape, and moving,
  deleting and changing the start, delay and duration of each; an effect the
  writer does not make is listed and moved, only its start changing.
- `chart` reads the charts Excel 2016 added (`cx:chartSpace`: waterfall,
  histogram, pareto, box and whisker, funnel, treemap, sunburst, map) into the
  JSON of classic charts, with the options of their series (`options`:
  subtotals, bins, quartiles, parents). `xlsx`, `pptx` and `docx` expose them
  like classic charts, read only: their frame moves and resizes, their parts
  and relationships are saved as they were, the fallback picture of a moved
  or renamed frame following it. `cx:binSize` and the other bin values are read
  as the text of their element, or as `val`. The Dart painter draws all but
  the map, which gets a substitute.
- Deleting an animated shape from a slide drops only the effects that aimed at
  it, with their builds and the click or group they leave empty; the other
  animations of the slide stay as they were.
- `docx` writes the changes made to a picture of the document into the XML
  Word wrote, touching only its size (`wp:extent`, `a:ext`), crop
  (`a:srcRect`), description, position (`wp:positionH`, `wp:positionV`) and
  wrapping; `Check` refuses any other change to a picture, which was lost
  silently before.
- In the Dart Word editor a click selects a picture, in the line or floating,
  with handles that resize it keeping its proportions (Shift frees them);
  Delete removes it and a floating picture is dragged to its place. The text
  wraps around small floating pictures (square, tight and through, drawn as
  their rectangle) on the sides `wrapText` says.
- The Dart package depends on `trame` 0.5.1: a `DocSession` no longer keeps a
  presence timer nor saves a draft after `dispose`.
- The Dart editors tell, in French, what a PDF export left aside: the missing
  characters and the kinds of drawing it ignored (color and image filters,
  blend modes, blurs, fills, other graphics).
- `agent` and `mcp` edit presentations and workbooks, directly and in view of
  everyone: fourteen tools (`slide_list`, `slide_read`, `shape_text_set`,
  `shape_add`, `slide_add`, `slide_delete`, `notes_set`, `sheet_list`,
  `range_read`, `cells_set`, `rows_insert`, `rows_delete`, `columns_insert`,
  `columns_delete`), and `comment_add` on a slide, through the same `Check`,
  batches, dry runs and versions as Word. The agent shows the room its
  selection and its recent edits (`recent` in its presence) for editors to
  highlight. `UndoMine` takes back only its edits, rebased over those of
  others, and fails with `ErrChanged` when someone changed the same content
  since, or inserted or deleted rows or columns that move what it would set
  back. It sets back the formulas, array formulas, merges, validations,
  conditional formats, filters, tables, print breaks and names that deleting
  rows or columns broke, and tells in `Record.Lost` the notes, others'
  comments and charts it cannot make again.
- `pptx` exposes the outer shadow of a shape (`a:effectLst/a:outerShdw`: color,
  blur, distance, direction) as its `shadow` attribute, read only (the
  effects are written back as they were); the slide painter draws it on the
  screen and in the PDF export. Shadows of the theme's effect styles, inner
  shadows, glows and reflections are not drawn, nor are those of the shapes
  of Word and Excel.
- `agent` keeps whom its revisions are for in the document, one `behalf` node
  per author and date written as a document variable of `settings.xml`
  (`docx.BehalfNode`, `docx.BehalfOf`), instead of in a journal of the
  session; two instances of the same name, even in the same second, are told
  apart. Deleting, replacing or formatting text the agent inserted for
  another user is now a revision, and the same user's text still goes away
  at once. `BehalfOf` also compares the author and date of the node, so two
  authors whose ids collide no longer share an attribution, and saving a
  Word document drops the `loffice.behalf.*` variables of lots no revision
  carries any more (other variables are untouched).
- `legacy` converts more of the `.xls` workbooks: the fonts within a text,
  links, notes, how sheets print (margins, headers, footers, breaks, fit),
  conditional formats, validations, filters on values and the protection of
  sheets. What stays unconverted (scales, bars and icons, other filter
  conditions) is still told in the losses. `xlsx` gains the "protect"
  attribute of a sheet and `Document.RichText`. The number format a
  conditional format sets is kept, and the values of a list written out in a
  validation lose the spaces that begin them, as in Excel and LibreOffice.
  Tests on workbooks made of their bytes (conditional format with a number
  format, validation list, link, note) run without the corpus.
- `xlsx` edits charts: the "charts" field of a sheet takes charts inserted
  from cells (`"source":"A1:C4"`, a clustered column, bar, line, pie,
  scatter or area chart, given its series by the server as Excel does),
  moved, resized, removed, and changed in type, title, legend, axis titles
  and series ranges. Each chart has an `id`, its part; a series is the one
  of its `index`, and a series added takes one the plot has not.
  `chart.New` writes a chart and `chart.Patch` rewrites only what changed;
  the values a chart caches follow the cells it reads when they change. The
  Dart workbook editor has Insert > Chart and the Chart Design and Format
  tabs.
- `formula` writes the `_xlfn.` prefixes of the Excel 2013 functions (BIT*,
  ARABIC, SHEET, RRI…) with French names corrected after Microsoft, and
  handles the names, prefixes and FREQUENCY of the statistical functions.
  MAP, BYROW and BYCOL pass references for a range, `CELL("contents")` and
  `CELL("type")` read the cell, and `CELL("filename")`, `INFO("numfile")` and
  `SHEETS()` answer on a real workbook. Finding circular references costs
  less, and renaming a sheet no longer looks for them; renaming that makes a
  reference valid looks for them again.
- `xlsx` Dart editor: notes can be edited in place, sorting moves the notes,
  their labels are those of Excel, and a table's total row stops at the
  first refusal. An unreadable list of tables is told explicitly in Go.
- OOXML Strict is translated by namespaces, relationship types and `uri`
  attributes only, never in the text. The docx and pptx fuzzers run with a
  lighter harness and an unreadable `styles.xml` is rewritten; CI takes the
  latest Go 1.26 for govulncheck.
- `pptx` and `docx` edit charts too: the "chart" attribute of a chart frame
  (pptx) or of a "chart" node of the document (docx, `chart-1`…, which the
  drawing names in "chartNode") takes a change of type, title or legend,
  written as a patch of the chart part alone. When the series read a table
  of cells of the workbook embedded with the chart, "chartData" holds that
  table (`xlsx.ChartTable`: categories, series by index, values): a table
  set rewrites the cells of the workbook, calculates its formulas, and gives
  the series their ranges and cached values, which the server sends back.
  A chart without such a workbook (a link, none, series apart) keeps its
  data read-only and the server refuses their edit. `xlsx.OpenChartBook`
  reads such a workbook on its own. The Dart Word and PowerPoint editors
  have the Chart Design and Format tabs and a pane of the data.

## 0.12.0 — 2026-11-04

- The PDF export of the Dart package writes what it left blank: pattern fills
  as tiling patterns of the preset's pixels, tiled pictures as tiling
  patterns of the picture, opaque PNG pictures as they are (Flate with its
  predictor, palettes included) and the others, transparent ones, as colors
  with their opacity as a soft mask, shadows (`drawShadow`) and blurs
  (`MaskFilter.blur`) as the shape grown in fainter and fainter layers. No
  method of a `Canvas` fails the export any more: the rest is written in
  its plainest form or left aside, and `PdfExport.ignored` (the `export`
  given to `wordPdf`, `deckPdf` and `workbookPdf`) tells what, as
  `missing` tells the characters.
- `formula` calculates the array shaping functions of Excel 365: TAKE, DROP,
  CHOOSECOLS, CHOOSEROWS, EXPAND, VSTACK, HSTACK, TOCOL, TOROW, WRAPCOLS,
  WRAPROWS and TEXTSPLIT, with their French names in the Dart formula text,
  and XLOOKUP and XMATCH spill when given several values to look up.
- `mcp` serves the `agent` over MCP (2025-06-18, written by hand): an
  `http.Handler` of the streamable transport for a host to mount beside its
  hub, and `Serve` for standard input and output, which `cmd/loffice-mcp`
  runs on the files of a directory. Sixteen tools (`doc_read`, `doc_search`,
  `text_replace`, `batch` with `dry_run` and `version`, `revision_accept`,
  `undo_mine`…) with their JSON schemas. The host's `Authorize` is asked on
  every request who calls and for which user, on which document, and
  refuses before anything is sent.
- `agent.Apply` returns the error of its context when it is cancelled while
  the hub does not answer, and leaves nothing behind.
- `pptx` and `docx` expose the drawing PowerPoint and Word record of a
  SmartArt, read-only: the `diagram` attribute of a `frame` of a slide and the
  `diagram` of a picture's `img` in Word hold its shapes, as the attributes of
  the shapes of a slide, with the box of their text. A frame of an OLE object
  or of another object has the picture it shows as `blip`, and Word reads the
  fallback of an `mc:AlternateContent` whose choice has nothing to draw. Saving
  without an edit keeps the files as they are. The Dart editors draw them, on
  screen and in PDF exports; the grey rectangle stands only for an object with
  nothing to draw.
- `xlsx` edits merged cells and links: a cell's `m` is refused when its area
  overlaps another, and a new field `link` (`{"url":"https://…"}`,
  `{"loc":"Sheet2!A1"}`, `"tip"`) is written as Excel writes it, a
  `hyperlink` element and an external relationship of the sheet. The Dart
  workbook editor has Merge & Center on the Home tab and Link on the Insert
  tab, and opens links with `onOpenLink`.
- `xlsx` edits conditional formatting and data validation: the "cf" and
  "valid" fields of a sheet (cell value, formula, top/bottom, duplicates, data
  bars, color scales and icon sets with their dxf formats; list, whole,
  decimal, date, time, text length and custom validations with their input and
  error messages). `Check` verifies their formulas and ranges; unchanged rules
  keep their XML. The "lists" field becomes "valid". The Dart editor draws
  every rule type, refuses an invalid entry, offers the values of a list in
  the cell, and has Home > Conditional formatting and Data > Data validation.
- Size limits are options, no longer global variables: `loffice.NewHub` and
  `loffice.Convert` take `Limits`, and `docx.Open`, `pptx.Open`, `xlsx.Open`
  and `legacy.Workbook` take theirs as an argument. The hub refuses a file
  over `MaxFileSize` (32 MiB by default) with `ErrTooLarge`. The defaults of
  `opc` shrink to 4096 parts, 64 MiB a part and 128 MiB in all, those of the
  cell data of a workbook to 64 MiB.
- `ErrNoMedia` is defined once, as `loffice.ErrNoMedia` that `docx.Media`
  and `pptx.Media` return; `xlsx.Document.Check` takes the author as
  `docx` and `pptx` do.

- `formula` calculates FREQUENCY, TREND, GROWTH, LINEST, LOGEST, RSQ, MMULT,
  MDETERM, MINVERSE, MUNIT, the normal, lognormal, Student, chi-squared, F,
  binomial, Poisson, exponential, gamma and beta distributions with their
  inverses and tests (NORM.DIST, T.TEST, CHISQ.TEST… and their compatibility
  names NORMDIST, TTEST…), CONFIDENCE.NORM, CONFIDENCE.T, SKEW, KURT,
  TRIMMEAN and PERCENTRANK.INC. The Dart editor knows their French names.
- The hub no longer goes down with a file: a panic of a format opening,
  checking or writing a file, or of the calculation following an edit, is
  an error returned, its stack logged. A calculation that failed starts
  over from the sheets and sends the formula cells as they are.
- `xlsx` reads the notes and the threaded comments of a sheet into the
  "note" and "thread" fields of their cell, so that they follow the rows and
  columns inserted or removed. Clients add, change and delete a note, reply
  to a thread, resolve it and delete it; the hub signs the author as for
  `docx` and `pptx`. They are written as Excel does: comments, the shape of
  each note, the threaded comments with their persons and the note that
  stands in for them in versions that do not know them.
- Dart: the spreadsheet editor shows a red triangle in the corner of a cell
  that holds a note and a violet one for a thread, a bubble over it under
  the pointer, a Review tab (New Comment, New Note, Edit Note, Delete, Show
  Comments) and the comments pane on the right.
- The hub serves `.dotm`, `.xltm`, `.potx` and `.potm`.
- Tables of xlsx are editable: the `tables` attribute of a sheet may be set
  to create a table, delete it or turn its total row on, and rows and
  columns may be inserted or removed across a table, its area, autoFilter,
  columns and calculated column formulas following. `formula` calculates
  structured references (`Table1[Col]`, `[@Col]`, `Table1[#Totals]`…), which
  follow a column renamed. The Dart editor has Insertion > Tableau, draws the
  built-in table styles, grows a table typed under its last row, and turns
  its total row on or converts it to a range from the menu of its cells.

## 0.11.1 — 2026-10-15

- trame 0.5.0: the hub beats with every ping, and the Dart session takes a
  link that beat and then stayed quiet for 65 s for gone and reconnects,
  where a link the network dropped without a word looked open for minutes.
  Reconnection delays are spread so that the clients a cut dropped do not
  all come back in the same second.

## 0.11.0 — 2026-10-11

- `xlsx` reads how a sheet prints into its "print" attribute (`Print`):
  paper, orientation, scale or the pages it is fitted to, margins, page
  order, first page number, centering, gridlines and headings, the rows and
  columns pages start at, header and footer. Clients may set it; it is
  checked, its breaks move with the rows and columns inserted or removed,
  and it is written back beside what the worksheet keeps of its printer.
- Dart: `onExport` on the spreadsheet editor adds File > Export as PDF. The
  sheets in view are cut into the pages they print on: the print area or
  the cells that hold or show something, the rows and columns every page
  repeats, manual breaks, the scale asked for or the one that fits, hidden
  rows and columns left out, header and footer with their codes, charts,
  chart sheets on a page of their own. Not done: pictures in headers,
  comments, the cut Excel makes with the metrics of a printer (pages may
  break a row or a column apart from where Excel breaks them).
- Dart: the spreadsheet editor has a Page Layout tab: margins, orientation,
  paper, print area, page breaks, fitting to pages or scale, printed
  gridlines and headings.

## 0.10.0 — 2026-10-10

- Dart: the package ships the free fonts that stand in for Office's
  (Carlito, Caladea, Liberation Sans, Serif and Mono) as assets. The editors
  load them when one first opens, through `OfficeFonts`, and lay out no text
  before: lines break where Office breaks them without the host bundling
  anything. `OfficeFonts.register` takes them from elsewhere.
- Dart: `onExport` on the Word and PowerPoint editors adds File > Export as
  PDF. The pages are drawn as on screen, then written as lines, curves and
  text set in the fonts of the package, embedded as subsets: the text is
  selected, searched and copied, and the lines break where the editor
  breaks them. JPEG pictures are embedded as they are. Left out: shadows
  and blurs, tiled pictures; a pattern fill is a plain color; characters no
  font of the package has are left blank, and told. The spreadsheet editor
  does not export yet.
- Dart: the column of the backstage is a Material of its own, as its tiles
  ask.

## 0.9.0 — 2026-10-10

- `legacy` converts the Excel workbooks of 97 to 2003 (`.xls`) into `.xlsx`
  files: sheets, cells with their values, formulas (shared and array ones
  included) and formats, sizes of rows and columns, merged cells, frozen
  panes, filtered areas, names, the 1904 date system. `legacy.Workbook`
  returns the workbook and what the file held that it does not (charts,
  drawings, comments, links, conditional formats, validation, pivot tables,
  macros…). Workbooks protected by a password and those of before Excel 97
  are refused for what they are. `loffice.Convert` picks the conversion by
  the extension of the file, `loffice.Legacy` lists those it takes.
- `xlsx` writes a font, a fill or a border once however many cell formats
  share it, and the date system of a workbook when it changes.
- Dart: in a browser, Ctrl+V in Word, Excel and a text box of PowerPoint
  pastes what the browser hands the page, without reading the clipboard:
  Firefox no longer asks to confirm with its own « Paste » button. The paste
  of the ribbon and of the menus still reads it.

## 0.8.9 — 2026-10-10

- Dart: Word draws its links as links again, not as chips. The card of
  `linkCard` over a link pointed at stays.

## 0.8.8 — 2026-10-09

- Dart: `linkCard` on the Word and PowerPoint editors is the card of the host
  over a link — what it leads to — shown while the link is pointed at and,
  on a touch screen, by a tap in a document only read. Word draws its links
  as chips.

## 0.8.7 — 2026-10-09

- Dart: `commands` on the Word, PowerPoint and plain text editors are the
  keywords of the host an `@` typed in the text starts. A `Command` with a
  `search` proposes what to mention for what is typed after it; what is
  picked is written as a link (by its name in plain text). One with an
  `answer` takes the rest of the paragraph as a question and writes its
  answer in its place: the editor is held meanwhile, Escape gives up.
- Dart: links open — `onOpenLink`, on a click with Ctrl or, in a document
  only read, alone. PowerPoint draws them in the color of the theme,
  underlined.
- `pptx` writes the links a client asks for (`link`, `{"url":"…"}`), as `docx`
  does. Both take an address of the web, of mail, or a name ("urn:") that
  only the host that wrote it knows how to open.

## 0.8.6 — 2026-10-08

- Dart: `hosted` on the three editors. A host that draws undo, redo and who
  else is in the document in a bar of its own asks the ribbon to leave them
  out.
- `pptx` keeps the comments part of a slide that never had a comment.

## 0.8.5 — 2026-10-05

- On trame 0.3.0: a workbook follows the edits as trame now asks, told who
  made them (without it the formulas would stop being calculated again). A
  compile-time check keeps `Follower` honest.

## 0.8.4 — 2026-10-05

- `pptx` reads, adds, edits and deletes the comments of PowerPoint
  ("comment" nodes under their slide: author, initials, date, place,
  the comment they answer, their text), through `p:cmLst` and the list of
  authors. The hub signs the comments a client adds with its name, as in
  Word; `Document.Check` takes the author. The modern comments of
  Microsoft 365 are left as they are.
- Dart: Review > New Comment and Show Comments open the comments of the
  slide beside it, with balloons where they sit on the slide. The pane is
  Word's, shared in `chrome/comments_pane.dart`; PowerPoint's comments
  cannot be resolved. The notes are called "Notes" in the ribbon, as
  PowerPoint calls them.

## 0.8.3 — 2026-10-05

- `pptx` reads the background of a table style, "tblBg", which Themed
  Style 2 and its accents fill the table with. `tablestyles.json` is also
  written for the Dart package (`builtin_styles.dart`).
- Dart: Table Design > Styles shows PowerPoint's gallery: the styles of
  the presentation, then Office's light, medium and dark ones, drawn with
  the options of the table. The built-in styles are drawn even when the
  presentation does not hold them.
- Dart: Layout > Split Cells splits a cell that is not merged into the
  columns and rows asked for, sharing its column and row, the cells of the
  other rows and columns merged across them. Layout > Cell Size types the
  height and width of a cell in centimeters, the table growing with them.
- Dart: a group keeps the box of its shapes when one is moved, resized or
  turned, as PowerPoint keeps it, growing and shrinking around them; the
  shapes stay where they are on the slide, the group turned or not.
- `pptx` reads the transition of a slide into "transition" (`Transition`:
  its effect and options, its duration, when the show goes on), and
  writes it back when a client changes it, under the mc:AlternateContent
  of PowerPoint 2010 for a duration no speed gives or an effect it adds.
- Dart: the slide show plays the transitions (fade, through black, push,
  wipe, split, cover, uncover, zoom; the others fade), goes on by itself
  after the time a slide gives, and not on a click when a slide says so;
  nothing is drawn outside the slide. Slides without a transition no
  longer fade. The Transitions tab picks the effect, its options, its
  duration, applies it to all slides, and sets when the show goes on;
  a transition picked plays over the slide, as Preview plays it again.
- Dart: Slide Show > Presenter View (Alt+F5) shows the slide with, beside
  it, the next one and the notes, the time spoken above, which pauses and
  restarts, and the slide's number below.

## 0.8.1 — 2026-10-05

- PowerPoint tables are read, drawn and edited. `pptx` gives a table's
  frame "tbl" (its style and options) and "grid" (the widths of its
  columns), and nodes for its rows ("tr", "h") and cells ("tc"): their
  text as a shape's, their spans and merges, fill, borders, margins and
  anchor. Rows and cells created or deleted by clients are written back,
  a row short of the grid's columns filled with empty cells. The deck
  carries the table styles of the presentation in "tblStyles" and
  "tblStyleDef", and Office's 74 built-in styles those it names without
  holding them (`tablestyles.json`, made from the corpus by
  `go test ./pptx -run BuiltinStyles -update`).
- Dart: tables are drawn as PowerPoint lays them out, rows growing with
  their text, cells taking the parts of their style in Office's order;
  a click in a cell types into it, Tab and Shift+Tab go from cell to
  cell, Tab in the last adds a row, Escape selects the table. Insert >
  Table picks the size of a new table; the Layout tab inserts and deletes
  rows and columns, merged cells growing and shrinking with them, and
  turns the table style options on and off. The shape fill colors a cell,
  the outline its borders.
- Dart: a drag from one cell to another, or Shift and a click, selects a
  block of cells, grown to hold the merged cells it cuts; the formatting
  and fill go to all of them, Delete empties them. Layout > Merge merges
  them into the first, which takes their text, and splits a merged cell
  back. The edges of columns and rows are dragged with the mouse: an
  inner edge shares the width of its two columns, the last widens the
  table, a row goes no lower than its text.
- Dart: the Table Design tab holds the table style options, Shading and
  Borders, and the pen Borders draws with, its weight and color: on the
  edges named of the cells selected, or of the whole table, the cells
  across an outer edge taking the line on their side. Filling or
  outlining a table selected goes to its cells, where the server took
  neither for the table itself.
- `pptx` gives a cell "vert", the direction of its text, and writes it
  back.
- Dart: vertical text ("vert", "vert270", and East Asian and Mongolian
  vertical text as "vert") is drawn turned a quarter, in shapes and cells,
  and edited as drawn: clicks, carets and selections. A cell of vertical
  text is as high as its longest line. Text Direction, in Home >
  Paragraph and in the Layout tab, turns the text of shapes and cells;
  the Layout tab aligns the text of cells left, center and right, and to
  their top, middle and bottom.
- Dart: a click on a group selected, or on another shape of the group
  whose shape is selected, selects the shape of the group under it, which
  then moves, resizes, rotates and nudges in its group, and takes text
  typed; the group is outlined around it. Its order among the shapes of
  the group changes as on a slide.
- Fixed: shapes moved or resized with the mouse went back where they were
  when the button was released; only rotations were kept (since 0.2.0).

## 0.8.0 — 2026-10-04

- The hub, `ot` and the Dart session moved to
  [trame](https://github.com/citadellefr/trame), shared with Bref. The API of
  `loffice` is unchanged: `Peer`, `Options`, `Store` and the errors are
  trame's, `Hub` adds `Media` and `AddPicture` to trame's. `ot` is now
  `github.com/citadellefr/trame/ot`.
- Dart: `ot` and `DocSession` come from `package:trame`, still exported by
  `package:loffice/loffice.dart`. The package depends on trame by git and is
  no longer publishable (`publish_to: none`).

## 0.7.0 — 2026-10-02

- Renamed L'Office: the module is `github.com/citadellefr/loffice`, its
  root package `loffice`, the Dart package `loffice` (`LofficeStrings`),
  and the test variables `LOFFICE_*`. Versions up to 0.6.0 were published
  as `github.com/citadellefr/bref`, a name that now belongs to a markdown
  editor.

## 0.6.0 — 2026-10-01

- Charts are drawn in the three editors, not yet edited. The package
  `chart` reads a chart part into what a client draws it from: plots,
  series with the values Office cached and the cells they come from, axes,
  title, legend, labels, DrawingML fills and lines. `pptx` gives it to a
  frame as "chart", `docx` to a drawing in the "chart" of its "img", and
  `xlsx` to a sheet in "charts", with the anchors, which the server's
  revision moves with rows and columns and whose references follow
  renamed sheets; a chart sheet's "kept" node carries its "chart".
- Dart: `ChartPainter` draws bars, lines, areas, scatters, bubbles, pies,
  doughnuts and radars as Office lays them out, value axes scaled as Excel
  scales them (`Scale.auto`). Slides, Word pages and sheets show their
  charts; Excel reads the series from its cells as they change, hidden
  rows left out, but for pivot charts.

## 0.5.4 — 2026-09-30

- The Dart editors no longer freeze at the first keystroke on the web:
  deltas were composed in an endless loop, `1 << 53` being 0 once
  compiled to JavaScript.

## 0.5.3 — 2026-09-29

- Tracked changes of Word documents: text and paragraph marks inserted or
  deleted read as "ins"/"del" (author) and "insd"/"deld" (date); a
  revision whose keys are removed was accepted or rejected, its element
  dropped. Revisions a client makes are written by `docx` and signed:
  `Check` refuses one by another author than the peer, but for a copy of
  one the document holds. `trackRevisions` of settings.xml is the "track"
  attribute of the document node.
- `WordEditor` tracks what is typed, deleted, pasted and replaced when the
  document does, accepts and rejects changes (one, all, and go to the
  next), steps through them, bars changed lines in the margin and tells
  in its status bar whether changes are tracked; the Review tab and
  Ctrl+Shift+E.

## 0.5.2 — 2026-09-29

- Comments of Word documents: `docx` reads them into "comment" nodes
  (author, initials, date, resolved, the comment answered) with their
  anchors in the flows, and writes those changed, added, answered,
  resolved and deleted. The hub signs a comment added with the name of
  its peer: `hello` tells a client its name (`DocSession.name`).
  `WordEditor` lists them beside the pages, in the order of the text:
  written, answered, edited, resolved and deleted there, their ranges
  highlighted; the Review tab and Ctrl+Alt+M.
- `WordEditor` joins the paragraphs a deletion across flows meets in.
- Fixed: `WordEditor` did not lay the document out again after an edit.

## 0.5.1 — 2026-09-28

- Pictures inserted in Word documents: the hub keeps a picture a client
  sends (`Hub.AddPicture`, PNG, JPEG or GIF of 20 MB at most) and the
  document writes it with its drawing when one shows it; `WordEditor`
  inserts it, picked and sent by the host (`onPicture`), no wider than
  the text.

## 0.5.0 — 2026-09-28

- `docx`: Word documents read into trees and written back, only the parts
  that changed: blocks of the body, headers and footers; paragraphs as
  flows (formatting of paragraphs and characters as keys, the XML read
  riding along, hyperlinks, fields, revisions and content controls around
  runs kept); tables, rows and cells; sections; styles, lists, theme and
  settings for the editor; footnotes and endnotes; pictures and text
  boxes described. 2 285
  documents of the corpus rewritten and 2 257 edited: no error added to
  the Open XML SDK validator's. The hub serves `.docx`, `.docm` and
  `.dotx`.
- `docx`: what a client asks for without XML is written by the server:
  page breaks, page numbers and other fields, links; the styles and lists
  of Word a file lacks (Titre 1, puces, numéros) offered, and written into
  it when a paragraph takes them.
- Dart: `WordEditor`. Pages laid out as Word lays them out: styles and
  their inheritance, lists, tab stops and leaders, tables with their
  styles, merged cells and borders, sections, columns, headers and
  footers with their page numbers, pictures inline and floating, text
  boxes, page breaks, widows and orphans, paragraphs kept together.
  Typing and the keys of Word, formatting of characters and paragraphs,
  the style gallery, bullets and numbers, tables inserted and edited,
  margins, orientation, paper size and columns, headers, footers and page
  numbers, zoom; selections across paragraphs and tables, Ctrl+A; find
  and replace; footnotes at the bottom of their page and endnotes after
  the text; the carets of the others. A keystroke lays out again
  only the paragraphs it changed: 30 ms in 150 pages. The 2 276 documents
  of the corpus laid out without error.
- The relationships named across parts are shared by `pptx` and `docx`
  (`internal/partrel`); the validator compares errors wherever they moved.

## 0.4.0 — 2026-09-28

- `xlsx`: list validations shown in the sheets' "lists", moved and
  renamed with the cells and sheets they read.
- `xlsx`: conditional formats read into the sheets' "cf" and calculated
  by the server into a "looks" node under each sheet: formulas, top and
  bottom values, averages, duplicates, color scales, data bars and icon
  sets, calculated again after each edit on the sheets they read.
- `xlsx`: filters of sheets read into their "filter", which the editor
  sets; filters of other kinds kept as the file has them, moved with
  their columns.
- `formula`: formulas calculated in cells other than the one they were
  written for; `Context.Result`.
- `formula`: SUBTOTAL leaves out the rows a filter hides, and those hidden
  by hand from 101 on, and the subtotals it reads; AGGREGATE and its
  options. A source may tell the rows it hides (`Rows`); a change in
  column 0 calculates again the subtotals reading the row.
- `xlsx`: ranges read the cells typed below those they read last, which
  they left out once the sheet's size was known.
- Dart: lists of values offered in cells, values out of them refused as
  Excel does; conditional formats painted; filters set, applied and
  cleared from arrows on their first row, Ctrl+Shift+L.
- Dart: the editors laid out for phones: a ribbon of one row whose tab is
  chosen from a list, slides in a strip under the slide, pinch to zoom.
- Dart: AutoSum of a filtered list writes SUBTOTAL; the status bar counts
  the cells shown; AGREGAT.

## 0.3.1 — 2026-09-28

- `xlsx`: CSV files read as workbooks of one sheet, fields read as the
  French version of Excel reads them (leading zeros kept), written back
  with their separator, quotes, encoding and line breaks: a file saved
  unedited is the same. The hub serves `.csv`.
- Dart: the Excel editor keeps a CSV file to its one sheet and says that
  only the values shown are saved.
- `xlsx`, `formula`, `ot`: a sheet of 100 000 × 20 opens with 40 % less
  memory and in a third less time; 10 000 formulas are calculated again
  in less than half the time. The targets are measured in CI.
- `internal/charset`: Windows-1252, shared by text and CSV files.

## 0.3.0 — 2026-09-27

- `ot`: grids of cells in nodes: cells set field by field, rows and
  columns inserted and removed; cells checked and kept without decoding
  them.
- `xlsx`: workbooks read into trees of sheets, grids and cell formats, and
  written back, only the sheets that changed; shared strings appended,
  formats derived from those of the file, sheets added, deleted, moved
  and renamed, defined names.
- `xlsx`: what the file keeps as XML (conditional formats, validations,
  links, filters, drawings, tables, comments, pivot tables, charts) moves
  with the rows and columns inserted and removed.
- `formula`: formulas parsed and calculated with the coercions and errors
  of Excel, 223 functions, number formats written in the workbook's
  locale, French by default; an engine that calculates again only what a
  change reaches.
- `bref`: the hub serves workbooks and follows each edit with its own:
  formulas moved and renamed, values calculated again.
- `internal/xmldom`: `Clone`; `Insert` passes over the children a schema
  order does not name.
- `opc`: `MarshalRelationships`.
- `tools/validate`: the calculation chain, which Excel makes again, may be
  dropped; parts under names with backslashes bring no new errors.
- corpus: Calc test documents from LibreOffice.

## 0.2.0 — 2026-09-26

- `ot`: documents are trees of nodes with attributes and text, changed by
  edits; the hub, its protocol and plain text files use them.
- `ot`: no edit deletes the final paragraph mark of a flow.
- `internal/xmldom`: elements that keep their bytes, patched rather than rebuilt.
- `drawingml`: colors, fills, lines, geometries, positions, paragraph, run
  and body properties as JSON; text bodies as flows and back.
- `tools/presets`: the preset shapes of DrawingML, for Go and Dart.
- `pptx`: presentations read into trees and written back, only the parts
  that changed; slides added, copied, moved and deleted; notes.
- `bref`: the hub serves presentations and their pictures (`Hub.Media`).
- `pptx`: pictures in backgrounds and theme fills; trees of test
  presentations in `testdata/pptx` for the Dart package.
- `tools/validate`: edited documents may lose parts, those added must be
  valid.
- corpus: Impress test documents from LibreOffice.

## 0.1.0 — 2026-09-26

- `opc`: read and write OPC packages, keeping untouched parts byte for byte.
- `internal/xmltok`: allocation-free XML tokenizer for document parts.
- `internal/xmlcanon`: canonical comparison of XML parts.
- `opc`: `[Content_Types].xml` keeps the order of its rules when rewritten.
- `tools/validate`: Open XML SDK validation of rewritten packages, in CI.
- `opc`: an entry renamed from backslashes takes the spelling of its override.
- corpus: Writer test documents from LibreOffice.
- `internal/prototype/pagination`: measures how closely Word's page breaks are reproduced.
- `ot`: text flows, deltas, composition and transformation, with vectors for the Dart package.
- `bref`: the hub, which orders, rebases and relays edits, catches up reconnecting clients and saves plain text files.
- `dart`: the Flutter package, with the session and a plain text editor.
