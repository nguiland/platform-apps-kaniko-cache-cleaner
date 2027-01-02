package pagination

const (
	messageCouldNotBuildPaginationPath = "could not build pagination path"
	messageCouldNotReadPaginationLink  = "could not read pagination link"
)

const (
	messageFormatInvalidPageNumberInNextLink = "next-page link %s has an invalid page number"

	messageFormatInvalidHeaderValue  = "pagination header %s has an invalid value: %s"
	messageFormatNegativeHeaderValue = "pagination header %s has a negative value: %d"

	messageFormatNextPageLinkPointsToWrongPage = "pagination link points to page %d after page %d"

	messageFormatPageIsEmptyBeforeTotalCountIsReached = "pagination reported %d total items but page %d is empty"
)

const (
	DefaultPageQueryParameter   = "page"
	DefaultTotalCountHeaderName = "X-Total-Count"
)

const (
	linkRelationNext = "next"
)

const (
	headerNameLink = "Link"
)

const (
	linkParameterRelation = "rel"
)
