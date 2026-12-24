#!/usr/bin/perl -p
# Masks the private values of a text: the temp folder, the home folder, the user name, the host
# name (MASK_HOST) and the usual token formats. Not every secret: read the result before you
# share it.
#
# Usage: perl mask.pl < in > out          (a filter: capture.sh)
#        perl -i mask.pl file...           (in place: archive.sh)
BEGIN { ($tmp = $ENV{TMPDIR} // '') =~ s#/+$##; }
s/\Q$tmp\E/\$TMPDIR/g if length $tmp;
s/\Q$ENV{HOME}\E/~/g if length $ENV{HOME};
s/\b\Q$ENV{USER}\E\b/<user>/g if length $ENV{USER};
s/\b\Q$ENV{MASK_HOST}\E\b/<host>/g if length $ENV{MASK_HOST};
s/\b(gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|glpat-[A-Za-z0-9_-]{20,}|sk-ant-[A-Za-z0-9_-]{20,}|sk-[A-Za-z0-9_-]{20,}|xox[abprs]-[A-Za-z0-9-]{10,}|AKIA[0-9A-Z]{16})/<masked>/g;
