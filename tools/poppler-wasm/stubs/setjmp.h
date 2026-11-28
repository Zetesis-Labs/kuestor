#pragma once
#include <stdlib.h>
typedef int jmp_buf[1];
#define setjmp(x) 0
static inline void longjmp(jmp_buf b, int v) { (void)b; (void)v; abort(); }
