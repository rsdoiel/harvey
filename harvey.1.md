---
title: harvey
section: 1
header: user manual
footer: version 0.0.21 d6890c8
date: 2026-10-20
author: R. S. Doiel
---

# NAME

harvey — work with a small language model

# SYNOPSIS

harvey [-h|--help] [-v|--version] [-l|--license]

harvey VERB [ARGUMENTS...]

harvey

# DESCRIPTION

harvey sends a question to a model running under Ollama on this machine and
writes the answer, then a line with the tokens used, the size of the context
window and the time taken. The model sees nothing of the questions before.

Before a question is sent, harvey looks for its words in the cmarkfind index
sets named in the settings and in the knowledge base. It sends the sections that
match best, up to about 1500 tokens, asks the model to cite them and to say when
they do not answer, and lists them after the answer by the numbers it was given.
A section of a dated page or record is shown with its day.
With no set named and no knowledge base, the question is sent by itself.

The model is set in agents/harvey.yaml or chosen with /model. A choice made with
/model lasts until harvey ends, so "harvey model NAME" in the shell only checks
that the model is installed.

Ctrl+C ends a question from a script.

With no verb and a terminal, harvey opens its screen, where Ctrl+D on an empty
line quits. When its input or output is not a terminal, harvey runs the input
as a script, without the screen.

# COMMANDS

On the screen and in a script a command is "/" and a name. In the shell the
name is a verb of harvey, without the "/". Any other line is a question. A line
that starts with "//" is a question that starts with "/".

A script stops at the first line that fails.

Each answer is also written as a Markdown file with what was sent to the model.
/mark records how good it was; an answer you do not mark stays blank. /export
writes questions and answers without the marks, for another model to judge. A
SESSION is the name of a log without ".jsonl".

/ask QUESTION...
: ask a question, as a line without a command does

/export [SESSION...]
: write marked questions, or those of the named sessions, without their marks

/help [NAME]
: show the help, or tell about one command

/mark 1|2|3 [NOTE]
: mark the last answer good, partly or wrong

/model [NAME]
: list the installed models, or choose one

/version
: show the version

/license
: show the license

# OPTIONS

-h, --help
: the same as the help verb

-v, --version
: the same as the version verb

-l, --license
: the same as the license verb

# FILES

agents/harvey.yaml
: the settings, in the current directory. It may be missing, and help, version
  and license do not read it. Anything but these keys is wrong:

    model
    : the model questions are sent to

    context_tokens
    : the size of the context window, prompt and answer together; 8192 if not
      set. A question that does not fit is refused, not cut.

    sets
    : a list of cmarkfind index sets to search, such as [blog]. Their pages are
      read from disk for a set of a folder made with "cmarkfind indexer build
      -name"; for any other set only the text the search gives is used. A set
      is as current as its last build.

agents/knowledge.db
: the knowledge base kb keeps, in the current directory. Its records and
  observations are searched when it is there. Records that are superseded,
  rejected or cancelled are left out.

agents/sessions/
: one log for each run that asks a question, SESSION.jsonl, and one file for
  each question, SESSION-N.md. Only their owner may read them.

# EXIT STATUS

0
: success

2
: bad command line or command

65
: the question is longer than the context window, the server's reply is not what
  was expected, or the knowledge base cannot be searched

66
: the model is not installed, an index set cannot be read, or there is nothing
  to mark or export

69
: Ollama cannot be reached, or it failed

74
: a read or write failed, or the reply ended early

75
: a question was interrupted

77
: agents/harvey.yaml may not be read

78
: agents/harvey.yaml is wrong, or no model is chosen
