from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_channel_figures import AutomationChannelFigures
    from .automation_enroll_figures import AutomationEnrollFigures
    from .automation_notify_figures import AutomationNotifyFigures
    from .automation_opt_out_figures import AutomationOptOutFigures
    from .automation_path_figures import AutomationPathFigures
    from .automation_results import AutomationResults
    from .automation_set_field_figures import AutomationSetFieldFigures
    from .automation_split_figures import AutomationSplitFigures
    from .automation_step_figures import AutomationStepFigures
    from .automation_version_step_figures import AutomationVersionStepFigures
    from .automation_wait_until_figures import AutomationWaitUntilFigures
    from .link_clicks import LinkClicks
    from .message_revenue import MessageRevenue
    from .revenue_per_recipient import RevenuePerRecipient

@dataclass
class AutomationReport(AdditionalDataHolder, BackedModel, Parsable):
    """
    An automation's engagement figures over its whole history and its results over a period
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Delivery and engagement over the Automation's whole send history, one block per Channelthat sent, even if a later version removed it.
    channels: Optional[list[AutomationChannelFigures]] = None
    # Each Enroll step by its Step id, summed over every version that had it: the Enrollments itmade and the entries it skipped, by reason, counted in the current period on the moment theEnrollment left the Step (ADR 0125). In Step id order: one entry per Enroll step anyEnrollment left in the period.
    enroll_steps: Optional[list[AutomationEnrollFigures]] = None
    # One entry per clicked link, most clicked first
    links: Optional[list[LinkClicks]] = None
    # Each Notify step by its Step id, summed over every version that had it: the Enrollments whoseNotice it queued and those it skipped, by reason, counted in the current period on the momentthe Enrollment left the Step (ADR 0125). In Step id order: one entry per Notify step anyEnrollment left in the period.
    notify_steps: Optional[list[AutomationNotifyFigures]] = None
    # Each Record opt-out step by its Step id, summed over every version that had it: the Enrollmentswhose Contact it opted out, or found opted out already, and those it skipped, by reason,counted in the current period on the moment the Enrollment left the Step (ADR 0277). In Step idorder: one entry per Record opt-out step any Enrollment left in the period.
    opt_out_steps: Optional[list[AutomationOptOutFigures]] = None
    # Each path of a Branch (its unknown path included), of a Split and of a Wait for event by itsfork's Step id and its own id: the enrollments that took it and how many of them reached thegoal, over the automation's whole history, each summed over every version that had the path.Sorted by the newest of those versions, then by the fork's place there and the path's place inthe fork: one entry per path an enrollment took, so a path none took has none
    paths: Optional[list[AutomationPathFigures]] = None
    # What the automation's enrollments did over the chosen period and the period before it
    results: Optional[AutomationResults] = None
    # Orders credited to the automation and their net revenue, over its whole history (ADR 0064)
    revenue: Optional[MessageRevenue] = None
    # The automation's attributed revenue over its tracked messages on every channel, over its whole history (ADR 0191); untracked messages excluded, not revenue per Contact
    revenue_per_recipient: Optional[RevenuePerRecipient] = None
    # Each Set field step by its Step id, summed over every version that had it: the Enrollments itwrote for and those it skipped, by reason, counted in the current period on the moment theEnrollment left the Step (ADR 0125). In Step id order: one entry per Set field step anyEnrollment left in the period.
    set_field_steps: Optional[list[AutomationSetFieldFigures]] = None
    # Each Split of the version read (the `version` query, the live one by default): its paths'figures over that version's enrollments and each path other than the first, the control,against the control (ADR 0192). Publishing a new version starts the comparison again, so anearlier version is read by its number. Empty for a version with no Split
    splits: Optional[list[AutomationSplitFigures]] = None
    # The send Steps' messages by Step id, each summed over every version that had the Step andsorted by the newest of those versions, then by its place there: one entry per Step any of theautomation's messages was sent from or an active enrollment's send waits at now
    steps: Optional[list[AutomationStepFigures]] = None
    # The send Steps' messages by version and Step id, in version order and, within a version, inits Step order
    version_steps: Optional[list[AutomationVersionStepFigures]] = None
    # Each Wait until by its Step id, summed over every version that had it: the enrollments thatleft it in the current period without waiting, because its date had no moment ahead within 366days (ADR 0126). In Step id order: one entry per Wait until any enrollment left so, so one thatevery enrollment waited on has none
    wait_until_steps: Optional[list[AutomationWaitUntilFigures]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationReport:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationReport
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationReport()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_channel_figures import AutomationChannelFigures
        from .automation_enroll_figures import AutomationEnrollFigures
        from .automation_notify_figures import AutomationNotifyFigures
        from .automation_opt_out_figures import AutomationOptOutFigures
        from .automation_path_figures import AutomationPathFigures
        from .automation_results import AutomationResults
        from .automation_set_field_figures import AutomationSetFieldFigures
        from .automation_split_figures import AutomationSplitFigures
        from .automation_step_figures import AutomationStepFigures
        from .automation_version_step_figures import AutomationVersionStepFigures
        from .automation_wait_until_figures import AutomationWaitUntilFigures
        from .link_clicks import LinkClicks
        from .message_revenue import MessageRevenue
        from .revenue_per_recipient import RevenuePerRecipient

        from .automation_channel_figures import AutomationChannelFigures
        from .automation_enroll_figures import AutomationEnrollFigures
        from .automation_notify_figures import AutomationNotifyFigures
        from .automation_opt_out_figures import AutomationOptOutFigures
        from .automation_path_figures import AutomationPathFigures
        from .automation_results import AutomationResults
        from .automation_set_field_figures import AutomationSetFieldFigures
        from .automation_split_figures import AutomationSplitFigures
        from .automation_step_figures import AutomationStepFigures
        from .automation_version_step_figures import AutomationVersionStepFigures
        from .automation_wait_until_figures import AutomationWaitUntilFigures
        from .link_clicks import LinkClicks
        from .message_revenue import MessageRevenue
        from .revenue_per_recipient import RevenuePerRecipient

        fields: dict[str, Callable[[Any], None]] = {
            "channels": lambda n : setattr(self, 'channels', n.get_collection_of_object_values(AutomationChannelFigures)),
            "enrollSteps": lambda n : setattr(self, 'enroll_steps', n.get_collection_of_object_values(AutomationEnrollFigures)),
            "links": lambda n : setattr(self, 'links', n.get_collection_of_object_values(LinkClicks)),
            "notifySteps": lambda n : setattr(self, 'notify_steps', n.get_collection_of_object_values(AutomationNotifyFigures)),
            "optOutSteps": lambda n : setattr(self, 'opt_out_steps', n.get_collection_of_object_values(AutomationOptOutFigures)),
            "paths": lambda n : setattr(self, 'paths', n.get_collection_of_object_values(AutomationPathFigures)),
            "results": lambda n : setattr(self, 'results', n.get_object_value(AutomationResults)),
            "revenue": lambda n : setattr(self, 'revenue', n.get_object_value(MessageRevenue)),
            "revenuePerRecipient": lambda n : setattr(self, 'revenue_per_recipient', n.get_object_value(RevenuePerRecipient)),
            "setFieldSteps": lambda n : setattr(self, 'set_field_steps', n.get_collection_of_object_values(AutomationSetFieldFigures)),
            "splits": lambda n : setattr(self, 'splits', n.get_collection_of_object_values(AutomationSplitFigures)),
            "steps": lambda n : setattr(self, 'steps', n.get_collection_of_object_values(AutomationStepFigures)),
            "versionSteps": lambda n : setattr(self, 'version_steps', n.get_collection_of_object_values(AutomationVersionStepFigures)),
            "waitUntilSteps": lambda n : setattr(self, 'wait_until_steps', n.get_collection_of_object_values(AutomationWaitUntilFigures)),
        }
        return fields
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        writer.write_collection_of_object_values("channels", self.channels)
        writer.write_collection_of_object_values("enrollSteps", self.enroll_steps)
        writer.write_collection_of_object_values("links", self.links)
        writer.write_collection_of_object_values("notifySteps", self.notify_steps)
        writer.write_collection_of_object_values("optOutSteps", self.opt_out_steps)
        writer.write_collection_of_object_values("paths", self.paths)
        writer.write_object_value("results", self.results)
        writer.write_object_value("revenue", self.revenue)
        writer.write_object_value("revenuePerRecipient", self.revenue_per_recipient)
        writer.write_collection_of_object_values("setFieldSteps", self.set_field_steps)
        writer.write_collection_of_object_values("splits", self.splits)
        writer.write_collection_of_object_values("steps", self.steps)
        writer.write_collection_of_object_values("versionSteps", self.version_steps)
        writer.write_collection_of_object_values("waitUntilSteps", self.wait_until_steps)
        writer.write_additional_data_value(self.additional_data)
    

