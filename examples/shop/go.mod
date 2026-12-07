module example.com/shop

go 1.22

require (
	example.com/b v1.0.0
	example.com/lib v1.5.0
)

// Pinned during an old incident and never removed.
replace example.com/lib => example.com/lib v1.2.0

// A fix for b v0.9.0, from before b was upgraded.
replace example.com/b v0.9.0 => example.com/b v1.0.0

// Left over from a dependency that was removed.
replace example.com/gone => ../gone
