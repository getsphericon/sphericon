import "../../common/onsite-form-display.tsp";

using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** Who can see the On-site form. */
enum SiteOnsiteFormAudience {
  everyone,
  anonymous,
  known,
  inSegment,
  notInSegment,
}

/** The material and local rules a draft will use when published. */
model SiteOnsiteFormDefinition {
  @minLength(1)
  @maxLength(200)
  title: string;

  @maxLength(2000)
  description: string;

  audience: SiteOnsiteFormAudience;

  /** The Segment selected for a membership or exclusion audience. */
  segmentId?: EntityId;

  /** Include a required email field. */
  email?: boolean;

  /** Include a first-name field mapped to the Contact's first name. */
  firstName?: boolean;

  /** Optional text displayed next to the visitor's unchecked permission checkbox. */
  @maxLength(2000)
  permissionStatement?: string;

  ...FormDisplayRules;

  /** Start and end of display. ISO dates or times without an offset use the Workspace zone. */
  schedule?: FormScheduleInput;
}

model FormScheduleInput {
  startsAt: string;
  endsAt: string;
}

/** A write replaces the draft of an On-site form. */
@takesTheRead(SiteOnsiteFormResource)
model SiteOnsiteFormInput {
  name: Name;
  definition: SiteOnsiteFormDefinition;
}

/** Create an inactive On-site form. Omitting format creates a popup. */
@takesTheRead(SiteOnsiteFormResource)
model SiteOnsiteFormCreateInput {
  name: Name;
  definition: SiteOnsiteFormDefinition;
  format?: SiteOnsiteFormFormat;
}

/** An On-site form and the revision a Publish approves. */
@resource("onsite-forms")
@segment("onsite-forms")
@parentResource(SiteWorkspaceResource)
model SiteOnsiteFormResource {
  @key
  id: EntityId;

  name: string;
  format: SiteOnsiteFormFormat;
  revision: Revision;
}

@tag("Site On-site forms")
interface SiteOnsiteForms {
  /** Create an inactive form with a draft. */
  @createsResource(SiteOnsiteFormResource)
  @autoRoute
  @post
  @requiresPermissions(#[])
  create(
    ...ResourceCollectionParameters<SiteOnsiteFormResource>,
    @body body: SiteOnsiteFormCreateInput,
  ): SiteOnsiteFormResource | Problem;

  /** Save the next draft. */
  @autoRoute
  @put
  @requiresPermissions(#[])
  update(
    ...ResourceParameters<SiteOnsiteFormResource>,
    @body body: SiteOnsiteFormInput,
  ): SiteOnsiteFormResource | Problem;

  /** Make the approved definition live. */
  @action("publish")
  @autoRoute
  @requiresPermissions(#[Permission.onsiteFormsPublish])
  publish(
    ...ResourceParameters<SiteOnsiteFormResource>,
    @body body: RevisionInput,
  ): SiteOnsiteFormResource | Problem;

  /** Stop showing the form. Visitors have one hour to finish the version already on screen. */
  @action("deactivate")
  @autoRoute
  @requiresPermissions(#[])
  deactivate(...ResourceParameters<SiteOnsiteFormResource>):
    | SiteOnsiteFormResource
    | Problem;

  /** Archive the form and stop accepting submissions from all versions immediately. */
  @action("archive")
  @autoRoute
  @requiresPermissions(#[])
  archive(...ResourceParameters<SiteOnsiteFormResource>):
    | SiteOnsiteFormResource
    | Problem;

  /** Restore the form as inactive. Previously closed versions remain closed. */
  @action("unarchive")
  @autoRoute
  @requiresPermissions(#[])
  unarchive(...ResourceParameters<SiteOnsiteFormResource>):
    | SiteOnsiteFormResource
    | Problem;
}
