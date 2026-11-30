package opc

import (
	"fmt"
	"sort"
)

// Relationship represents a single OPC relationship: a directed, typed link
// from a source part (or the package itself) to a target part or external
// resource, identified by a relationship ID (e.g. "rId1").
type Relationship struct {
	rID        string
	relType    string
	targetRef  string
	isExternal bool
	targetPart *Part
}

// Relationships is a collection of Relationship objects owned by a single
// source (a Part or the package root). It provides lookup, addition,
// deletion, and XML serialisation of the relationship items.
type Relationships struct {
	baseURI string
	rels    map[string]*Relationship
}

// NewRelationships creates an empty Relationships collection with the given
// base URI (used to compute relative target references).
func NewRelationships(baseURI string) *Relationships {
	return &Relationships{
		baseURI: baseURI,
		rels:    make(map[string]*Relationship),
	}
}

// AddPartRelationship creates a relationship from this collection to an
// internal target part and adds it to the collection. The targetRef is
// computed as a relative path from the collection's base URI.
func (rs *Relationships) AddPartRelationship(relType string, targetPart *Part, rID string) *Relationship {
	rel := &Relationship{
		rID:        rID,
		relType:    relType,
		isExternal: false,
		targetPart: targetPart,
		targetRef:  targetPart.Partname().RelativeRef(rs.baseURI),
	}
	rs.rels[rID] = rel
	return rel
}

// AddExtRelationship creates a relationship from this collection to an
// external resource identified by targetRef and adds it to the collection.
func (rs *Relationships) AddExtRelationship(relType string, targetRef string, rID string) *Relationship {
	rel := &Relationship{
		rID:        rID,
		relType:    relType,
		targetRef:  targetRef,
		isExternal: true,
	}
	rs.rels[rID] = rel
	return rel
}

// GetOrAdd returns the existing relationship matching the given type and
// target part, or creates a new one with the next available RID if none
// matches.
func (rs *Relationships) GetOrAdd(relType string, targetPart *Part) *Relationship {
	rel := rs.findMatchingPart(relType, targetPart)
	if rel != nil {
		return rel
	}
	rID := rs.NextRID()
	return rs.AddPartRelationship(relType, targetPart, rID)
}

// GetOrAddExtRel returns the RID of an existing external relationship
// matching the given type and target ref, or creates a new one and returns
// its RID.
func (rs *Relationships) GetOrAddExtRel(relType string, targetRef string) string {
	rel := rs.findMatchingExt(relType, targetRef)
	if rel != nil {
		return rel.rID
	}
	rID := rs.NextRID()
	rs.AddExtRelationship(relType, targetRef, rID)
	return rID
}

// PartWithReltype returns the first internal target part whose relationship
// has the given type, or nil if none matches.
func (rs *Relationships) PartWithReltype(relType string) *Part {
	rel := rs.getRelOfType(relType)
	if rel == nil {
		return nil
	}
	if rel.isExternal {
		return nil
	}
	return rel.targetPart
}

// RelatedParts returns a map of RID to *Part for every internal (non-external)
// relationship in the collection.
func (rs *Relationships) RelatedParts() map[string]*Part {
	result := make(map[string]*Part)
	for rID, rel := range rs.rels {
		if !rel.isExternal {
			result[rID] = rel.targetPart
		}
	}
	return result
}

// XML serialises the relationships collection into an OPC relationships XML
// document. Items are sorted by RID for deterministic output.
func (rs *Relationships) XML() []byte {
	relsEl := NewRelationshipsElement()

	rIDs := make([]string, 0, len(rs.rels))
	for rID := range rs.rels {
		rIDs = append(rIDs, rID)
	}
	sort.Strings(rIDs)

	for _, rID := range rIDs {
		rel := rs.rels[rID]
		targetMode := RTM_INTERNAL
		if rel.isExternal {
			targetMode = RTM_EXTERNAL
		}
		child := NewRelationshipElement(rID, rel.relType, rel.targetRef, targetMode)
		relsEl.AddChild(child)
	}

	return serializePartXML(relsEl)
}

// Len returns the number of relationships in the collection.
func (rs *Relationships) Len() int {
	return len(rs.rels)
}

// Get returns the relationship with the given RID, or nil if not found.
func (rs *Relationships) Get(rID string) *Relationship {
	return rs.rels[rID]
}

// Delete removes the relationship identified by the given RID from the
// collection.
func (rs *Relationships) Delete(rID string) {
	delete(rs.rels, rID)
}

// findMatchingPart searches the collection for an internal relationship
// matching the given type and target part.
func (rs *Relationships) findMatchingPart(relType string, targetPart *Part) *Relationship {
	for _, rel := range rs.rels {
		if rel.relType == relType && !rel.isExternal && rel.targetPart == targetPart {
			return rel
		}
	}
	return nil
}

// findMatchingExt searches the collection for an external relationship
// matching the given type and target reference string.
func (rs *Relationships) findMatchingExt(relType string, targetRef string) *Relationship {
	for _, rel := range rs.rels {
		if rel.relType == relType && rel.isExternal && rel.targetRef == targetRef {
			return rel
		}
	}
	return nil
}

// getRelOfType returns the first relationship with the given type, or nil if
// none exists. If multiple match, the first one (iteration order) is returned.
func (rs *Relationships) getRelOfType(relType string) *Relationship {
	for _, rel := range rs.rels {
		if rel.relType == relType {
			return rel
		}
	}
	return nil
}

// NextRID returns the next available relationship ID in the sequence
// "rId1", "rId2", ..., skipping any already in use.
func (rs *Relationships) NextRID() string {
	for n := 1; n <= len(rs.rels)+1; n++ {
		candidate := fmt.Sprintf("rId%d", n)
		if _, ok := rs.rels[candidate]; !ok {
			return candidate
		}
	}
	return fmt.Sprintf("rId%d", len(rs.rels)+1)
}

// RID returns the relationship ID (e.g. "rId1").
func (rel *Relationship) RID() string {
	return rel.rID
}

// RelType returns the relationship type URI.
func (rel *Relationship) RelType() string {
	return rel.relType
}

// TargetRef returns the target reference string (a relative path for internal
// relationships, or an absolute URI for external ones).
func (rel *Relationship) TargetRef() string {
	return rel.targetRef
}

// IsExternal returns true if this relationship points to an external resource
// outside the package.
func (rel *Relationship) IsExternal() bool {
	return rel.isExternal
}

// TargetPart returns the target *Part for internal relationships and true,
// or (nil, false) for an external relationship, whose target has no part.
func (rel *Relationship) TargetPart() (*Part, bool) {
	if rel.isExternal {
		return nil, false
	}
	return rel.targetPart, true
}

// SetTargetRef updates the target reference string for this relationship.
func (rel *Relationship) SetTargetRef(ref string) {
	rel.targetRef = ref
}
