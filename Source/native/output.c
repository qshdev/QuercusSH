//go:build native && !windows

#define _GNU_SOURCE

#include <errno.h>
#include <stdio.h>

#include "commands.h"

int QshStart(void) {
  static char buffer[64 * 1024];
  return setvbuf(stdout, buffer, _IOFBF, sizeof buffer);
}

int EndOutput(int error) {
  if (fflush(stdout) != 0 && error == 0) {
    return errno;
  }
  return error;
}
