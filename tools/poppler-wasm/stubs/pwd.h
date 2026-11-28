#pragma once
#include <sys/types.h>
struct passwd { char *pw_name; char *pw_dir; };
static inline struct passwd *getpwnam(const char *n) { (void)n; return 0; }
static inline struct passwd *getpwuid(uid_t u) { (void)u; return 0; }
static inline uid_t getuid(void) { return 0; }
