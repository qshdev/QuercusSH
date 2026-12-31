//go:build native && !windows

#define _GNU_SOURCE

#include <errno.h>
#include <stdio.h>
#include <time.h>

#include "commands.h"

int QshDate(const char* format) {
  time_t now = time(NULL);
  struct tm date = {0};
  tzset();
  localtime_r(&now, &date);

  char text[1024] = "";
  strftime(text, sizeof text, format, &date);
  int error = puts(text) < 0 ? errno : 0;
  return EndOutput(error);
}
