from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .connection_settings_fault import ConnectionSettingsFault
    from .connection_standing_reported_max_per_day import ConnectionStanding_reportedMaxPerDay
    from .connection_standing_reported_max_per_second import ConnectionStanding_reportedMaxPerSecond
    from .connection_standing_warning import ConnectionStandingWarning
    from .hold_reason import HoldReason
    from .provider_enforcement import ProviderEnforcement
    from .timestamp import Timestamp

@dataclass
class ConnectionStanding(AdditionalDataHolder, BackedModel, Parsable):
    """
    What the provider says about a Connection's account (ADR 0327). A stopped account or refused credentials hold every Integration through the Connection; the rest are warnings. A save of new credentials clears all of it.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # What the provider last said it is doing about the account's sending; null is nothing.
    enforcement: Optional[ProviderEnforcement] = None
    # Why the Connection holds every Integration through it, `settings_unusable`, `provider_stopped` or `provider_refused`; null when it holds none.
    hold: Optional[HoldReason] = None
    # When the quota was last read, successfully or not; null before the first read.
    quota_checked_at: Optional[Timestamp] = None
    # Whether the last read succeeded and carried no quota: the provider does not tell it, and only the limit set on the Connection applies.
    quota_not_reported: Optional[bool] = None
    # When the read first failed, in the failing run it is still in; null while reads succeed. A failed read warns and never lifts an earlier stop.
    quota_unavailable_since: Optional[Timestamp] = None
    # When a send found the provider refusing the Connection's credentials; null while none has.
    refused_at: Optional[Timestamp] = None
    # The most messages per rolling 24 hours the provider reports the account allows; null when it reports none.
    reported_max_per_day: Optional[ConnectionStanding_reportedMaxPerDay] = None
    # The most messages per second the provider reports the account allows; null when it reports none.
    reported_max_per_second: Optional[ConnectionStanding_reportedMaxPerSecond] = None
    # Whether the provider last said the account is in its sandbox.
    sandbox: Optional[bool] = None
    # Why the app cannot use the stored settings, which holds every Integration through the Connection until a new authorization; null while it can.
    settings_fault: Optional[ConnectionSettingsFault] = None
    # Since when the app cannot use the stored settings; null while it can.
    settings_stopped_at: Optional[Timestamp] = None
    # What is worth flagging about the account; empty when nothing is.
    warnings: Optional[list[ConnectionStandingWarning]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ConnectionStanding:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ConnectionStanding
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ConnectionStanding()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .connection_settings_fault import ConnectionSettingsFault
        from .connection_standing_reported_max_per_day import ConnectionStanding_reportedMaxPerDay
        from .connection_standing_reported_max_per_second import ConnectionStanding_reportedMaxPerSecond
        from .connection_standing_warning import ConnectionStandingWarning
        from .hold_reason import HoldReason
        from .provider_enforcement import ProviderEnforcement
        from .timestamp import Timestamp

        from .connection_settings_fault import ConnectionSettingsFault
        from .connection_standing_reported_max_per_day import ConnectionStanding_reportedMaxPerDay
        from .connection_standing_reported_max_per_second import ConnectionStanding_reportedMaxPerSecond
        from .connection_standing_warning import ConnectionStandingWarning
        from .hold_reason import HoldReason
        from .provider_enforcement import ProviderEnforcement
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "enforcement": lambda n : setattr(self, 'enforcement', n.get_enum_value(ProviderEnforcement)),
            "hold": lambda n : setattr(self, 'hold', n.get_enum_value(HoldReason)),
            "quotaCheckedAt": lambda n : setattr(self, 'quota_checked_at', n.get_object_value(Timestamp)),
            "quotaNotReported": lambda n : setattr(self, 'quota_not_reported', n.get_bool_value()),
            "quotaUnavailableSince": lambda n : setattr(self, 'quota_unavailable_since', n.get_object_value(Timestamp)),
            "refusedAt": lambda n : setattr(self, 'refused_at', n.get_object_value(Timestamp)),
            "reportedMaxPerDay": lambda n : setattr(self, 'reported_max_per_day', n.get_object_value(ConnectionStanding_reportedMaxPerDay)),
            "reportedMaxPerSecond": lambda n : setattr(self, 'reported_max_per_second', n.get_object_value(ConnectionStanding_reportedMaxPerSecond)),
            "sandbox": lambda n : setattr(self, 'sandbox', n.get_bool_value()),
            "settingsFault": lambda n : setattr(self, 'settings_fault', n.get_enum_value(ConnectionSettingsFault)),
            "settingsStoppedAt": lambda n : setattr(self, 'settings_stopped_at', n.get_object_value(Timestamp)),
            "warnings": lambda n : setattr(self, 'warnings', n.get_collection_of_enum_values(ConnectionStandingWarning)),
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
        writer.write_enum_value("enforcement", self.enforcement)
        writer.write_enum_value("hold", self.hold)
        writer.write_object_value("quotaCheckedAt", self.quota_checked_at)
        writer.write_bool_value("quotaNotReported", self.quota_not_reported)
        writer.write_object_value("quotaUnavailableSince", self.quota_unavailable_since)
        writer.write_object_value("refusedAt", self.refused_at)
        writer.write_object_value("reportedMaxPerDay", self.reported_max_per_day)
        writer.write_object_value("reportedMaxPerSecond", self.reported_max_per_second)
        writer.write_bool_value("sandbox", self.sandbox)
        writer.write_enum_value("settingsFault", self.settings_fault)
        writer.write_object_value("settingsStoppedAt", self.settings_stopped_at)
        writer.write_collection_of_enum_values("warnings", self.warnings)
        writer.write_additional_data_value(self.additional_data)
    

