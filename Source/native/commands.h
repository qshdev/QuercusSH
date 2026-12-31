#ifndef QUERCUS_NATIVE_COMMANDS_H_
#define QUERCUS_NATIVE_COMMANDS_H_

#include <stdbool.h>
#include <stddef.h>

/*
  COMMANDS
*/

typedef struct {
  size_t line;
  bool middle;  //no new line at the end
} Counter;

int QshCat(const char* path);
int QshCatLines(const char* path, Counter* counter);
int QshList(const char* path, bool colors);
int QshDate(const char* format);
int QshMakeDir(const char* path, bool parents);
int QshHistory(const char* path, bool print, bool colors, size_t* total);

//one name in each line
int QshPrograms(const char* folders, const char* start, char** names);
int QshFiles(const char* folder, const char* start, char** names);

/*
  OUTPUT
*/

int QshStart(void);
int EndOutput(int error);

#endif
