package main

// The independent crane-sheet generator writes OOXML entities before its
// sheets are inserted into the combined workbook. Renaming only literal
// apostrophes leaves formulas referring to unrelated existing worksheets.
