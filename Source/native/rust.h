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

typedef struct Script Script;  //only rust looks inside

bool qsh_is_protected(Text path, Text home);
int32_t qsh_remove(Text path);

Script* qsh_script_open(Text line);
bool qsh_script_add(Script* script, Text line);
Text qsh_script_text(const Script* script);
void qsh_script_close(Script* script);

#endif  //QUERCUS_NATIVE_RUST_H_
