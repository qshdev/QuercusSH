#ifndef QUERCUS_NATIVE_NAMES_H_
#define QUERCUS_NATIVE_NAMES_H_

#include <dirent.h>
#include <stddef.h>

/*
  NAMES: the files of a folder, sorted
*/

typedef struct {
  char** names;
  size_t count;
  size_t space;
} Names;

int ReadNames(Names* list, DIR* dir);  //0 = ok
void FreeNames(Names* list);

#endif  //QUERCUS_NATIVE_NAMES_H_
