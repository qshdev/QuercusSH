//go:build native && !windows

#define _GNU_SOURCE

#include <errno.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>

#include "commands.h"

static int MakeOne(const char* path) {
  return mkdir(path, 0755) == 0 ? 0 : errno;
}

static int MakeParents(const char* path) {  //the folders before the last one
  char* part = strdup(path);
  if (!part) {
    return errno;
  }

  int error = 0;
  for (char* c = part; *c != '\0' && error == 0; c++) {
    if (*c == '/' && c != part) {
      *c = '\0';
      error = MakeOne(part);
      *c = '/';
    }
    if (error == EEXIST) {
      error = 0;
    }
  }

  free(part);
  return error;
}

static bool IsFolder(const char* path) {
  struct stat info;
  return stat(path, &info) == 0 && S_ISDIR(info.st_mode);
}

int QshMakeDir(const char* path, bool parents) {
  if (!parents) {
    return MakeOne(path);
  }
  if (IsFolder(path)) {
    return 0;
  }

  int error = MakeParents(path);
  if (error == 0) {
    error = MakeOne(path);
  }
  if (error == EEXIST) {
    return IsFolder(path) ? 0 : ENOTDIR;
  }
  return error;
}
