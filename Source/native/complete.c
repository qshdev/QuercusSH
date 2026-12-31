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

static bool IsFolder(int folder, const struct dirent* file) {
  if (file->d_type != DT_LNK && file->d_type != DT_UNKNOWN) {
    return file->d_type == DT_DIR;
  }
  struct stat info;
  return fstatat(folder, file->d_name, &info, 0) == 0 && S_ISDIR(info.st_mode);
}

static bool IsHidden(const char* name, const char* start) {
  return strcmp(name, ".") == 0 || strcmp(name, "..") == 0 ||
         (name[0] == '.' && start[0] == '\0');
}

static void FindIn(const char* path, const char* start, bool programs,
                   FILE* names) {
  DIR* folder = opendir(path);
  if (!folder) {
    return;
  }

  size_t size = strlen(start);
  struct dirent* file;
  while ((file = readdir(folder)) != NULL) {
    const char* name = file->d_name;
    if (strncmp(name, start, size) != 0 || strchr(name, '\n') != NULL) {
      continue;
    }

    if (programs && IsProgram(dirfd(folder), name)) {
      fprintf(names, "%s\n", name);
    } else if (!programs && !IsHidden(name, start)) {
      fprintf(names, "%s%s\n", name, IsFolder(dirfd(folder), file) ? "/" : "");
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
    FindIn(path, start, true, out);
  }
  free(copy);
  return fclose(out) == 0 ? 0 : errno;
}

int QshFiles(const char* folder, const char* start, char** names) {
  size_t size = 0;
  FILE* out = open_memstream(names, &size);
  if (!out) {
    return errno;
  }

  FindIn(folder, start, false, out);
  return fclose(out) == 0 ? 0 : errno;
}
