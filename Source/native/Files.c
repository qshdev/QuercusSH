//go:build native && !windows

#define _GNU_SOURCE

#include "Files.h"

#include <dirent.h>
#include <errno.h>
#include <fcntl.h>
#include <poll.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <time.h>
#include <unistd.h>

#define BUFFER_SIZE (128 * 1024)

static char buffer[BUFFER_SIZE]; //less writes = more speed

static const Result OK = {"", 0};

static Result fail(const char *action) {
	return (Result){action, errno};
}

static int write_all(const char *text, size_t size) { //0 = ok
	while (size > 0) {
		ssize_t n = write(STDOUT_FILENO, text, size);

		if (n >= 0) {
			text += n;
			size -= (size_t)n;
		} else if (errno == EAGAIN) { //wait for the terminal
			struct pollfd out = {STDOUT_FILENO, POLLOUT, 0};
			poll(&out, 1, -1);
		} else if (errno != EINTR) {
			return -1;
		}
	}
	return 0;
}

/*
	CAT
*/

static ssize_t read_some(int file) {
	ssize_t n;
	do {
		n = read(file, buffer, BUFFER_SIZE);
	} while (n < 0 && errno == EINTR);
	return n;
}

Result qsh_cat(const char *path) { //piece by piece, big files are ok
	int file = open(path, O_RDONLY | O_CLOEXEC);
	if (file < 0) {
		return fail("open");
	}

	Result result = OK;
	ssize_t n;

	while ((n = read_some(file)) > 0) {
		if (write_all(buffer, (size_t)n) != 0) {
			result = fail("write");
			break;
		}
	}
	if (n < 0) {
		result = fail("read");
	}

	close(file);
	return result;
}

/*
	LS
*/

typedef struct {
	char **names;
	size_t count;
	size_t space;
} Names;

static int add_name(Names *list, const char *name) { //0 = ok
	if (list->count == list->space) {
		size_t space = list->space ? list->space * 2 : 64;
		char **names = realloc(list->names, space * sizeof *names);
		if (!names) {
			return -1;
		}
		list->names = names;
		list->space = space;
	}

	char *copy = strdup(name);
	if (!copy) {
		return -1;
	}
	list->names[list->count++] = copy;
	return 0;
}

static void free_names(Names *list) {
	for (size_t i = 0; i < list->count; i++) {
		free(list->names[i]);
	}
	free(list->names);
}

static int read_names(DIR *dir, Names *list) { //0 = ok
	for (;;) {
		errno = 0;
		struct dirent *entry = readdir(dir);
		if (!entry) {
			return errno ? -1 : 0;
		}

		const char *name = entry->d_name;
		if (strcmp(name, ".") == 0 || strcmp(name, "..") == 0) {
			continue;
		}
		if (add_name(list, name) != 0) {
			return -1;
		}
	}
}

static int compare(const void *a, const void *b) {
	return strcmp(*(char *const *)a, *(char *const *)b);
}

static int format_file(char *out, size_t size, const struct stat *info, const char *name, bool colors) {
	static const char *const months[] = {
		"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
	};
	static const char *const units[] = {"b", "kb", "mb", "gb"};

	long long bytes = info->st_size;
	int unit = 0;
	while (bytes >= 1024 && unit < 3) { //rounded
		bytes /= 1024;
		unit++;
	}

	struct tm date = {0};
	localtime_r(&info->st_mtime, &date);

	const char *format = "%lld%s %s %02d:%02d %s\n"; //file -- no color
	if (S_ISDIR(info->st_mode)) { //folder -- blue
		format = colors ? "%lld%s %s %02d:%02d \033[34m%s/\033[0m\n" : "%lld%s %s %02d:%02d %s/\n";
	}
	return snprintf(out, size, format, bytes, units[unit], months[date.tm_mon], date.tm_hour, date.tm_min, name);
}

static int print_names(int dir, const Names *list, bool colors) { //0 = ok
	size_t used = 0;

	for (size_t i = 0; i < list->count; i++) {
		struct stat info;
		if (fstatat(dir, list->names[i], &info, AT_SYMLINK_NOFOLLOW) != 0) {
			continue; //skip now
		}

		if (BUFFER_SIZE - used < 1024) { //a name has 255 max
			if (write_all(buffer, used) != 0) {
				return -1;
			}
			used = 0;
		}

		int n = format_file(buffer + used, BUFFER_SIZE - used, &info, list->names[i], colors);
		if (n > 0) {
			used += (size_t)n;
		}
	}

	return write_all(buffer, used);
}

Result qsh_list(const char *path, bool colors) {
	DIR *dir = opendir(path);
	if (!dir) {
		return fail("open");
	}

	tzset(); //the zone can change
	Names list = {0};
	Result result = OK;

	if (read_names(dir, &list) != 0) {
		result = fail("read");
	} else {
		if (list.count > 0) {
			qsort(list.names, list.count, sizeof *list.names, compare);
		}
		if (print_names(dirfd(dir), &list, colors) != 0) {
			result = fail("write");
		}
	}

	free_names(&list);
	closedir(dir);
	return result;
}
