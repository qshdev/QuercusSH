//go:build native && !windows

#define _GNU_SOURCE

#include <dirent.h>
#include <errno.h>
#include <fcntl.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <unistd.h>

#include "commands.h"

static bool IsProgram(int folder, const char* name) {
  struct stat info;
  return fstatat(folder, name, &info, 0) == 0 && S_ISREG(info.st_mode) &&
         faccessat(folder, name, X_OK, 0) == 0;
}

static void FindIn(const char* path, const char* start, FILE* names) {
  DIR* folder = opendir(path);
  if (!folder) {
    return;
  }

  struct dirent* file;
  while ((file = readdir(folder)) != NULL) {
    if (strncmp(file->d_name, start, strlen(start)) == 0 &&
        IsProgram(dirfd(folder), file->d_name)) {
      fprintf(names, "%s/", file->d_name);
    }
  }
  closedir(folder);
}

int QshPrograms(const char* folders, const char* start, char** names) {
  char* copy = strdup(folders);
  if (!copy) {
    return errno;
  }

  size_t size = 0;
  FILE* out = open_memstream(names, &size);  //only in memory
  if (!out) {
    free(copy);
    return errno;
  }

  char* next = NULL;
  for (char* path = strtok_r(copy, ":", &next); path != NULL;
       path = strtok_r(NULL, ":", &next)) {
    FindIn(path, start, out);
  }

  free(copy);
  return fclose(out) == 0 ? 0 : errno;
}
