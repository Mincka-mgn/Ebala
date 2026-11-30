package main

// A coordinate of zero is a valid boundary, not an empty row. Some spreadsheet
// engines treat the comparison 0<>"" as FALSE; ISNUMBER does not have this
// ambiguity and works for both calculated zero and other numeric coordinates.
