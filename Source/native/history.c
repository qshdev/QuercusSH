//go:build native && !windows

#define _GNU_SOURCE

#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <sys/types.h>

#include "commands.h"

int QshHistory(const char* path, bool print, bool colors, size_t* total) {
  const char* arrow = colors ? "\033[32m>\033[0m" : ">";
  *total = 0;

  FILE* file = fopen(path, "re");
  if (!file) {
    return errno == ENOENT ? 0 : errno;  //no history yet
  }

  char* line = NULL;
  size_t space = 0;
  ssize_t size;
  int error = 0;

  while (error == 0 && (size = getline(&line, &space, file)) > 0) {
    if (line[size - 1] == '\n') {
      line[--size] = '\0';
    }
    if (size == 0) {
      continue;
    }

    ++*total;
    if (print && printf(" %zu %s %s\n", *total, arrow, line) < 0) {
      error = errno;
    }
  }
  if (ferror(file)) {
    error = errno;
  }

  free(line);
  fclose(file);
  return EndOutput(error);
}
