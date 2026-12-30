//go:build native && !windows

#define _GNU_SOURCE

#include "names.h"

#include <errno.h>
#include <stdlib.h>
#include <string.h>

static int AddName(Names* list, const char* name) {  //0 = ok
  if (list->count == list->space) {
    size_t space = list->space ? list->space * 2 : 64;
    char** names = realloc(list->names, space * sizeof *names);
    if (!names) {
      return -1;
    }
    list->names = names;
    list->space = space;
  }

  char* copy = strdup(name);
  if (!copy) {
    return -1;
  }
  list->names[list->count++] = copy;
  return 0;
}

static int CompareNames(const void* a, const void* b) {
  return strcmp(*(char* const*)a, *(char* const*)b);
}

int ReadNames(Names* list, DIR* dir) {
  for (;;) {
    errno = 0;
    struct dirent* entry = readdir(dir);
    if (!entry) {
      break;
    }

    const char* name = entry->d_name;
    if (strcmp(name, ".") != 0 && strcmp(name, "..") != 0 &&
        AddName(list, name) != 0) {
      return -1;
    }
  }

  if (errno) {
    return -1;
  }
  if (list->count > 0) {
    qsort(list->names, list->count, sizeof *list->names, CompareNames);
  }
  return 0;
}

void FreeNames(Names* list) {
  for (size_t i = 0; i < list->count; i++) {
    free(list->names[i]);
  }
  free(list->names);
}
