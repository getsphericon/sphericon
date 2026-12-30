using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** What a Member wants of an Ad audience: kept in step, or its list deleted at the platform and then the Ad audience removed. */
enum SiteAdAudienceWanted {
  on,
  removed,
}

/** What the platform last said of the list. */
enum SiteAdAudienceState {
  /** No list the platform answered for yet. */
  pending,

  /** The platform still matches the list against its users. */
  processing,

  /** The platform shows ads to the list. */
  ready,

  /** The list has fewer people than the platform takes. It is sent again at the next sync. */
  tooSmall,

  /** The platform could not process the list. */
  failed,

  /** The platform no longer has the list. Nothing is sent until the Ad audience is turned on again. */
  missing,
}

/**
 * Why the last call did not do what it was made for. It is tried again. `setupRequired` says that
 * something is to be done at the platform first: a deletion refused because something there is built
 * on the list, or terms not accepted. An issue may stand beside a state the platform answered: a list it
 * should no longer have, with people who left, is still there.
 */
enum SiteAdAudienceIssue {
  connectionUnavailable,
  ...ConnectionCheckIssue,
}

/** Why nothing is sent, so that people who left stay in the list. */
enum SiteAdAudienceHold {
  /** The Connection is paused. */
  connectionPaused,

  /** The platform refuses the Connection's credentials. */
  connectionRefused,

  /** The app cannot use the Connection's stored settings. */
  connectionSettings,
}

/** An Ad audience: a list at an Ad platform kept in step with the people of one Segment version (ADR 0402). */
@resource("ad-audiences")
@parentResource(SiteSegmentResource)
model SiteAdAudienceResource {
  @key("adAudienceId")
  id: EntityId;

  connectionId: EntityId;
  connectionName: string;
  providerId: string;
  providerName: string;

  /** The smallest list the platform shows ads to; 0 when the Instance no longer has the platform. */
  minimumMembers: int32;

  /** What the list is called at the platform. */
  name: string;

  /** The number of the Segment version the list is of. */
  segmentVersion: VersionNumber;

  wanted: SiteAdAudienceWanted;
  state: SiteAdAudienceState;
  issue: SiteAdAudienceIssue | null;
  hold: SiteAdAudienceHold | null;

  /** How many people the last list the platform processed had. */
  peopleSent: int64;

  /** When the last list the platform processed was sent; null while it keeps none. */
  lastListAt: Timestamp | null;

  /**
   * Whether the platform may keep a list of the audience: one it was sent, processed or not, or one whose
   * making was never answered.
   */
  listMayStand: boolean;

  /** When the next call is due; null while nothing is due. */
  nextSyncAt: Timestamp | null;

  /** When a Member last stated that these people may be passed on for advertising. */
  statedAt: Timestamp;

  /** Who stated it; null once that User is deleted. */
  statedBy: string | null;
}

/** A Connection to an Ad platform, which a Segment has at most one Ad audience in. */
model SiteAdAudienceConnection {
  connectionId: EntityId;
  name: string;
  providerId: string;
  providerName: string;
  minimumMembers: int32;
}

/** The Ad audiences of a Segment, and the Workspace's Connections to an Ad platform. */
model SiteAdAudienceList {
  items: SiteAdAudienceResource[];

  /** Every Connection to an Ad platform, those the Segment has an Ad audience in included. */
  connections: SiteAdAudienceConnection[];
}

/** An Ad audience of a Connection, with the Segment whose people it holds. */
model SiteConnectionAdAudience {
  segmentId: EntityId;
  segmentName: string;
  audience: SiteAdAudienceResource;
}

/** The statement a Member makes for the people of one Segment version. */
model SiteAdAudienceStatement {
  /** The Segment's latest version, whose people the statement is about. */
  segmentVersion: VersionNumber;

  /** That these people may be passed on to the platform for advertising. */
  statementAccepted: boolean;
}

model SiteTurnOnAdAudienceInput {
  connectionId: EntityId;
  ...SiteAdAudienceStatement;
}

@tag("Site Ad audiences")
namespace SiteAdAudiences {
  /** List the Ad audiences of a Segment and the Connections one can be turned on in */
  @listsResource(SiteAdAudienceResource)
  @get
  @requiresPermissions(#[])
  @autoRoute
  op list(...ResourceCollectionParameters<SiteAdAudienceResource>):
    | SiteAdAudienceList
    | SiteErrorResponse;

  /** List the Ad audiences of a Connection, of whatever Segments, for the Connection's page */
  // A noun under another resource than the model's parent, which @autoRoute cannot build from the model.
  @route("/workspaces/{workspaceId}/connections/{connectionId}/ad-audiences")
  @get
  @requiresPermissions(#[])
  op listOfConnection(...ResourceParameters<ConnectionResource>):
    | {
        @statusCode statusCode: 200;
        @body body: SiteConnectionAdAudience[];
      }
    | SiteErrorResponse;

  /**
   * Turn an Ad audience on with the statement. One being turned off, or whose list the platform lost,
   * is turned on again.
   */
  @createsResource(SiteAdAudienceResource)
  @post
  @requiresPermissions(#[Permission.adAudiencesManage])
  @autoRoute
  op turnOn(
    ...ResourceCollectionParameters<SiteAdAudienceResource>,
    @body body: SiteTurnOnAdAudienceInput,
  ): SiteAdAudienceResource | SiteErrorResponse;

  /** Move the Ad audience to the Segment's latest version, with the statement */
  @post
  @requiresPermissions(#[Permission.adAudiencesManage])
  @action("take-version")
  @autoRoute
  op takeVersion(
    ...ResourceParameters<SiteAdAudienceResource>,
    @body body: SiteAdAudienceStatement,
  ): SiteAdAudienceResource | SiteErrorResponse;

  /** Send the list now, or try the deletion of a turned-off Ad audience now */
  @post
  @requiresPermissions(#[Permission.adAudiencesManage])
  @action("sync")
  @autoRoute
  op sync(...ResourceParameters<SiteAdAudienceResource>):
    | SiteAdAudienceResource
    | SiteErrorResponse;

  /** Turn the Ad audience off: its list is deleted at the platform in the background, then it is removed */
  @post
  @requiresPermissions(#[Permission.adAudiencesManage])
  @action("turn-off")
  @autoRoute
  op turnOff(...ResourceParameters<SiteAdAudienceResource>):
    | NoContentResponse
    | SiteErrorResponse;

  /** Remove the Ad audience and leave its list at the platform */
  @post
  @requiresPermissions(#[Permission.adAudiencesManage])
  @action("leave")
  @autoRoute
  op leave(...ResourceParameters<SiteAdAudienceResource>):
    | NoContentResponse
    | SiteErrorResponse;
}
