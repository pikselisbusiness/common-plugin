package v2

// SequencesAPI numbers the rows of a plugin's own tables per organization
// (article 1, 2, 3… in each organization), which the host DB API cannot do
// safely: it has no transactions or row locks.
type SequencesAPI interface {
	// NextId reserves and returns the next id of column in one of the
	// plugin's tables for the context organization. table is named without
	// the deployment's table prefix and must start with a prefix the plugin
	// declares in manifest tablePrefixes; any other table is refused.
	//
	// Each call reserves a new id, so a failed insert leaves a gap. The first
	// call for a table continues from the highest id already stored.
	NextId(context RequestContext, table string, column string) (int64, error)
}
