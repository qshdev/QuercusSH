#pragma once

#include <stdbool.h>

/*
	C: cat & ls
*/

typedef struct {
	const char *action; //what failed: open, read ...
	int error;          //errno, 0 = ok
} Result;

Result qsh_cat(const char *path);
Result qsh_list(const char *path, bool colors);
