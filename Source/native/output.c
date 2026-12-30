//go:build native && !windows

#include "output.h"

#include <errno.h>
#include <poll.h>
#include <stdarg.h>
#include <stdio.h>
#include <string.h>
#include <unistd.h>

static char buffer[64 * 1024];
static size_t used;

int WriteAll(const char* text, size_t size) {
  while (size > 0) {
    ssize_t n = write(STDOUT_FILENO, text, size);

    if (n >= 0) {
      text += n;
      size -= (size_t)n;
    } else if (errno == EAGAIN) {  //wait for the terminal
      struct pollfd out = {STDOUT_FILENO, POLLOUT, 0};
      poll(&out, 1, -1);
    } else if (errno != EINTR) {
      return -1;
    }
  }
  return 0;
}

int OutFlush(void) {
  size_t size = used;
  used = 0;
  return WriteAll(buffer, size);
}

int OutAdd(const char* text, size_t size) {
  if (size > sizeof buffer - used && OutFlush() != 0) {
    return -1;
  }
  if (size > sizeof buffer) {  //too big to save it
    return WriteAll(text, size);
  }

  memcpy(buffer + used, text, size);
  used += size;
  return 0;
}

int OutPrint(const char* format, ...) {  //only for short texts
  char text[1024];

  va_list args;
  va_start(args, format);
  int size = vsnprintf(text, sizeof text, format, args);
  va_end(args);

  if (size < 0) {
    return -1;
  }
  return OutAdd(text,
                (size_t)size < sizeof text ? (size_t)size : sizeof text - 1);
}
