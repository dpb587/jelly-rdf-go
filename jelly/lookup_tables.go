package jelly

type LookupTableEntry struct {
	ID     uint32
	String string
}

type LookupTables struct {
	Names     []LookupTableEntry
	Prefixes  []LookupTableEntry
	Datatypes []LookupTableEntry
}
