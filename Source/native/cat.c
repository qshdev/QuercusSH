//go:build native && !windows

#define _GNU_SOURCE

#include <errno.h>
#include <fcntl.h>
#include <string.h>
#include <unistd.h>

#include "commands.h"
#include "output.h"

static char piece[128 * 1024];  //piece by piece, big files are Ok

static ssize_t ReadPiece(int file) {
  ssize_t n;
  do {
    n = read(file, piece, sizeof piece);
  } while (n < 0 && errno == EINTR);
  return n;
}

static int AddLines(const char* text, size_t size, Counter* counter) {  //0 = ok
  while (size > 0) {
    if (!counter->middle && OutPrint("%6zu\t", ++counter->line) != 0) {
      return -1;
    }

    const char* end = memchr(text, '\n', size);
    size_t length = end ? (size_t)(end - text) + 1 : size;
    if (OutAdd(text, length) != 0) {
      return -1;
    }

    counter->middle = !end;
    text += length;
    size -= length;
  }
  return 0;
}

static Result CopyFile(const char* path,
                       Counter* counter) {  //counter NULL = no numbers
  int file = open(path, O_RDONLY | O_CLOEXEC);
  if (file < 0) {
    return (Result){"open", errno};
  }

  Result result = Ok();

  for (;;) {
    ssize_t n = ReadPiece(file);
    if (n < 0) {
      result = (Result){"read", errno};
    }
    if (n <= 0) {
      break;
    }

    int bad = counter ? AddLines(piece, (size_t)n, counter)
                      : WriteAll(piece, (size_t)n);
    if (bad) {
      result = (Result){"write", errno};
      break;
    }
  }

  if (OutFlush() != 0 && !result.error) {
    result = (Result){"write", errno};
  }
  close(file);
  return result;
}

Result QshCat(const char* path) { return CopyFile(path, NULL); }

Result QshCatLines(const char* path, Counter* counter) {  //cat -n
  return CopyFile(path, counter);
}
