#ifndef QUERCUS_NATIVE_COMMANDS_H_
#define QUERCUS_NATIVE_COMMANDS_H_

#include <stdbool.h>
#include <stddef.h>

/*
  COMMANDS in c: go calls these
*/

typedef struct {
  const char* action;  //what failed: open, read ...
  int error;           //errno, 0 = ok
} Result;

typedef struct {  //cat -n
  size_t line;
  bool middle;  //the last file had no \n at the end
} Counter;

Result QshCat(const char* path);
Result QshCatLines(const char* path, Counter* counter);
Result QshList(const char* path, bool colors);
Result QshHistory(const char* path, bool print, bool colors, size_t* total);

static inline Result Ok(void) { return (Result){"", 0}; }

#endif  //QUERCUS_NATIVE_COMMANDS_H_
