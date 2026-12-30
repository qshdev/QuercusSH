//go:build native && !windows

#define _GNU_SOURCE

#include <errno.h>
#include <fcntl.h>
#include <sys/stat.h>
#include <time.h>

#include "commands.h"
#include "names.h"
#include "output.h"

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

static int PrintAll(const Names* list, int dir, bool colors) {  //0 = ok
  for (size_t i = 0; i < list->count; i++) {
    struct stat info;
    if (fstatat(dir, list->names[i], &info, AT_SYMLINK_NOFOLLOW) != 0) {
      continue;  //skip now
    }
    if (PrintFile(list->names[i], &info, colors) != 0) {
      return -1;
    }
  }
  return OutFlush();
}

Result QshList(const char* path, bool colors) {
  DIR* dir = opendir(path);
  if (!dir) {
    return (Result){"open", errno};
  }

  tzset();  //the zone can change
  Names list = {0};
  Result result = Ok();

  if (ReadNames(&list, dir) != 0) {
    result = (Result){"read", errno};
  } else if (PrintAll(&list, dirfd(dir), colors) != 0) {
    result = (Result){"write", errno};
  }

  FreeNames(&list);
  closedir(dir);
  return result;
}
