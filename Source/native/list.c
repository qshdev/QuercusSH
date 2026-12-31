//go:build native && !windows

#define _GNU_SOURCE

#include <dirent.h>
#include <errno.h>
#include <fcntl.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <time.h>
#include <unistd.h>

#include "commands.h"

static int IsFile(const struct dirent* entry) {
  return strcmp(entry->d_name, ".") != 0 && strcmp(entry->d_name, "..") != 0;
}

static int ByName(const struct dirent** a, const struct dirent** b) {
  return strcmp((*a)->d_name, (*b)->d_name);
}

static int PrintFile(const char* name, const struct stat* info,
                     bool colors) {  //size & date & name
  static const char* const kMonths[] = {
      "Jan", "Feb", "Mar", "Apr", "May", "Jun",
      "Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
  };
  static const char* const kUnits[] = {"b", "kb", "mb", "gb"};

  long long size = info->st_size;
  int unit = 0;
  while (size >= 1024 && unit < 3) {
    size /= 1024;
    unit++;
  }

  struct tm date = {0};
  localtime_r(&info->st_mtime, &date);

  bool folder = S_ISDIR(info->st_mode);
  const char* blue = folder && colors ? "\033[34m" : "";
  const char* reset = folder && colors ? "\033[0m" : "";
  const char* slash = folder ? "/" : "";

  return printf("%lld%s %s %02d:%02d %s%s%s%s\n", size, kUnits[unit],
                kMonths[date.tm_mon], date.tm_hour, date.tm_min, blue, name,
                slash, reset);
}

int QshList(const char* path, bool colors) {
  struct stat info;
  if (stat(path, &info) != 0) {
    return errno;
  }
  if (!S_ISDIR(info.st_mode)) {
    int error = PrintFile(path, &info, colors) < 0 ? errno : 0;
    return EndOutput(error);
  }

  int folder = open(path, O_RDONLY | O_DIRECTORY | O_CLOEXEC);
  if (folder < 0) {
    return errno;
  }

  struct dirent** files = NULL;
  int count = scandir(path, &files, IsFile, ByName);
  int error = count < 0 ? errno : 0;
  tzset();

  for (int i = 0; i < count; i++) {
    const char* name = files[i]->d_name;
    if (error == 0 && fstatat(folder, name, &info, AT_SYMLINK_NOFOLLOW) == 0 &&
        PrintFile(name, &info, colors) < 0) {
      error = errno;
    }
    free(files[i]);
  }

  free(files);
  close(folder);
  return EndOutput(error);
}
