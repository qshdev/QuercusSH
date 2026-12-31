#ifndef QUERCUS_NATIVE_RUST_H_
#define QUERCUS_NATIVE_RUST_H_

#include <stdbool.h>
#include <stdint.h>

/*
  RUST
*/

bool qsh_ends_open(const char* line);
bool qsh_is_run(const char* line);
bool qsh_is_protected(const char* path, const char* home);
int32_t qsh_remove(const char* path);

#endif
