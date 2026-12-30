//go:build native && !windows

#define _GNU_SOURCE

#include <dirent.h>
#include <errno.h>
#include <fcntl.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <time.h>
#include <unistd.h>

#include "commands.h"
#include "output.h"

static int IsFile(const struct dirent* entry) {  //skip . & ..
  return strcmp(entry->d_name, ".") != 0 && strcmp(entry->d_name, "..") != 0;
}

static int ByName(const struct dirent** a, const struct dirent** b) {
  return strcmp((*a)->d_name, (*b)->d_name);
}

static int PrintFile(const char* name, const struct stat* info,
                     bool colors) {  //3kb Dec 12:30 name
  static const char* const kMonths[] = {
      "Jan", "Feb", "Mar", "Apr", "May", "Jun",
      "Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
  };
  static const char* const kUnits[] = {"b", "kb", "mb", "gb"};

  long long size = info->st_size;
  int unit = 0;
  while (size >= 1024 && unit < 3) {  //rounded
    size /= 1024;
    unit++;
  }

  struct tm date = {0};
  localtime_r(&info->st_mtime, &date);

  bool folder = S_ISDIR(info->st_mode);
  const char* blue = folder && colors ? "\033[34m" : "";  //folder -- blue
  const char* reset = folder && colors ? "\033[0m" : "";
  const char* slash = folder ? "/" : "";

  return OutPrint("%lld%s %s %02d:%02d %s%s%s%s\n", size, kUnits[unit],
                  kMonths[date.tm_mon], date.tm_hour, date.tm_min, blue, name,
                  slash, reset);
}

static int PrintAll(int dir, struct dirent** files, int count,
                    bool colors) {  //0 = ok
  for (int i = 0; i < count; i++) {
    const char* name = files[i]->d_name;
    struct stat info;
    if (fstatat(dir, name, &info, AT_SYMLINK_NOFOLLOW) != 0) {
      continue;  //skip now
    }
    if (PrintFile(name, &info, colors) != 0) {
      return -1;
    }
  }
  return OutFlush();
}

Result QshList(const char* path, bool colors) {
  int dir = open(path, O_RDONLY | O_DIRECTORY | O_CLOEXEC);
  if (dir < 0) {
    return (Result){"open", errno};
  }

  tzset();  //the zone can change
  Result result = Ok();
  struct dirent** files = NULL;
  int count = scandir(path, &files, IsFile, ByName);

  if (count < 0) {
    result = (Result){"read", errno};
  } else if (PrintAll(dir, files, count, colors) != 0) {
    result = (Result){"write", errno};
  }

  for (int i = 0; i < count; i++) {
    free(files[i]);
  }
  free(files);
  close(dir);
  return result;
}
