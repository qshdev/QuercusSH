#ifndef QUERCUS_NATIVE_OUTPUT_H_
#define QUERCUS_NATIVE_OUTPUT_H_

#include <stddef.h>

/*
  OUTPUT: less writes = more speed
*/

//0 = ok, -1 = look at errno

int WriteAll(const char* text, size_t size);  //now
int OutAdd(const char* text, size_t size);    //later
int OutPrint(const char* format, ...) __attribute__((format(printf, 1, 2)));
int OutFlush(void);

#endif  //QUERCUS_NATIVE_OUTPUT_H_
