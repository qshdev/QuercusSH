//go:build native && !windows

#define _GNU_SOURCE

#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <sys/types.h>

#include "commands.h"
#include "output.h"

static int PrintLine(size_t number, const char* line, size_t size,
                     bool colors) {  //0 = ok
  const char* format = colors ? " %zu \033[32m>\033[0m " : " %zu > ";
  if (OutPrint(format, number) != 0 || OutAdd(line, size) != 0) {
    return -1;
  }
  return OutAdd("\n", 1);
}

Result QshHistory(const char* path, bool print, bool colors,
                  size_t* total) {  //no file = no history
  *total = 0;

  FILE* file = fopen(path, "re");
  if (!file) {
    return errno == ENOENT ? Ok() : (Result){"open", errno};
  }

  Result result = Ok();
  char* line = NULL;
  size_t space = 0;
  ssize_t size;

  while ((size = getline(&line, &space, file)) > 0) {
    if (line[size - 1] == '\n') {
      size--;
    }
    if (size == 0) {  //nothing typed
      continue;
    }

    ++*total;
    if (print && PrintLine(*total, line, (size_t)size, colors) != 0) {
      result = (Result){"write", errno};
      break;
    }
  }

  if (ferror(file)) {
    result = (Result){"read", errno};
  }
  if (OutFlush() != 0 && !result.error) {
    result = (Result){"write", errno};
  }

  free(line);
  fclose(file);
  return result;
}
