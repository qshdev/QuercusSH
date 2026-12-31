//go:build native && !windows

#define _GNU_SOURCE

#include <errno.h>
#include <fcntl.h>
#include <stdio.h>
#include <stdlib.h>
#include <sys/types.h>
#include <unistd.h>

#include "commands.h"

int QshCat(const char* path) {
  int file = open(path, O_RDONLY | O_CLOEXEC);
  if (file < 0) {
    return errno;
  }

  static char piece[64 * 1024];
  int error = 0;
  ssize_t size;

  while (error == 0 && (size = read(file, piece, sizeof piece)) != 0) {
    if (size < 0) {
      error = errno;
    } else {
      fwrite(piece, 1, (size_t)size, stdout);
      error = EndOutput(0);
    }
  }

  close(file);
  return error;
}

int QshCatLines(const char* path, Counter* counter) {  //with numbers
  FILE* file = fopen(path, "re");
  if (!file) {
    return errno;
  }

  char* line = NULL;
  size_t space = 0;
  ssize_t size;
  int error = 0;

  errno = 0;
  while (error == 0 && (size = getline(&line, &space, file)) > 0) {
    if (!counter->middle) {
      printf("%6zu\t", ++counter->line);
    }
    counter->middle = line[size - 1] != '\n';

    if (fwrite(line, 1, (size_t)size, stdout) != (size_t)size) {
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
