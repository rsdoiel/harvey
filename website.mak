
# generated with CMTools 0.0.13 7ec384f

#
# Makefile for running pandoc on all Markdown docs ending in .md
#
PROJECT = harvey

PANDOC = $(shell which pandoc)

NO_PUBLISH = TODO.md SPEC.md

MD_PAGES = $(filter-out $(NO_PUBLISH),$(shell ls -1 *.md))

HTML_PAGES = $(MD_PAGES:.md=.html)

build: $(HTML_PAGES) $(MD_PAGES)

$(HTML_PAGES): $(MD_PAGES) .FORCE
	if [ -f $(PANDOC) ]; then $(PANDOC) --metadata title=$(basename $@) -s --to html5 $(basename $@).md -o $(basename $@).html \
		--lua-filter=links-to-html.lua \
		--lua-filter=add-col-scope.lua \
	    --template=page.tmpl; fi
	@if [ $@ = "README.html" ]; then mv README.html index.html; fi

clean:
	@rm *.html

.FORCE:
