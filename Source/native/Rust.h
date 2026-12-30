#pragma once

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

/*
	RUST: the same names of rust/src/lib.rs
*/

typedef struct { //a go string
	const char *start;
	size_t size;
} Text;

typedef struct {
	size_t end;
	size_t rest;
} Step;

Step qsh_first_step(Text line);
size_t qsh_pipe_start(Text step);
size_t qsh_comment_start(Text line);
bool qsh_is_compound(Text step);
bool qsh_is_protected(Text path, Text home);
int32_t qsh_remove(Text path);
