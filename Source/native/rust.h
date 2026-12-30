#ifndef QUERCUS_NATIVE_RUST_H_
#define QUERCUS_NATIVE_RUST_H_

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

/*
  RUST: the same names of rust/src/lib.rs
*/

typedef struct {  //a go string
  const char* start;
  size_t size;
} Text;

typedef struct {  //a rust text, give it back with qsh_free
  char* start;
  size_t size;
  size_t space;
} Buffer;

typedef struct {
  size_t end;
  size_t rest;
} Step;

Step qsh_first_step(Text line);
size_t qsh_pipe_start(Text step);
size_t qsh_comment_start(Text line);
bool qsh_is_compound(Text step);
ptrdiff_t qsh_variable_size(Text text);

Buffer qsh_find_files(Text pattern);
void qsh_free(Buffer buffer);

bool qsh_is_protected(Text path, Text home);
int32_t qsh_remove(Text path);

#endif  //QUERCUS_NATIVE_RUST_H_
