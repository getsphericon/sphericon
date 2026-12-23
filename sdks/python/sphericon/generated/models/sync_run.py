from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .stream_import_progress import StreamImportProgress
    from .sync_run_error import SyncRunError
    from .sync_run_kind import SyncRunKind
    from .sync_run_skipped_record import SyncRunSkippedRecord
    from .sync_run_state import SyncRunState

@dataclass
class SyncRun(AdditionalDataHolder, BackedModel, Parsable):
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # What the run has applied up to its last committed page.
    counts: Optional[StreamImportProgress] = None
    # The last failed read: of a failed run, or of a running one that waits to try again.
    error: Optional[SyncRunError] = None
    # Left out while the run goes on.
    finished_at: Optional[datetime.datetime] = None
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    id: Optional[str] = None
    # What started a Sync run: a Member's import, or the schedule's reconciliation.
    kind: Optional[SyncRunKind] = None
    # The last record of the run the app refused. The run skipped it and went on.
    last_skipped: Optional[SyncRunSkippedRecord] = None
    # Where a Sync run stands, or how it ended.
    run_state: Optional[SyncRunState] = None
    # The startedAt property
    started_at: Optional[datetime.datetime] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SyncRun:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SyncRun
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SyncRun()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .stream_import_progress import StreamImportProgress
        from .sync_run_error import SyncRunError
        from .sync_run_kind import SyncRunKind
        from .sync_run_skipped_record import SyncRunSkippedRecord
        from .sync_run_state import SyncRunState

        from .stream_import_progress import StreamImportProgress
        from .sync_run_error import SyncRunError
        from .sync_run_kind import SyncRunKind
        from .sync_run_skipped_record import SyncRunSkippedRecord
        from .sync_run_state import SyncRunState

        fields: dict[str, Callable[[Any], None]] = {
            "counts": lambda n : setattr(self, 'counts', n.get_object_value(StreamImportProgress)),
            "error": lambda n : setattr(self, 'error', n.get_object_value(SyncRunError)),
            "finishedAt": lambda n : setattr(self, 'finished_at', n.get_datetime_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(SyncRunKind)),
            "lastSkipped": lambda n : setattr(self, 'last_skipped', n.get_object_value(SyncRunSkippedRecord)),
            "runState": lambda n : setattr(self, 'run_state', n.get_enum_value(SyncRunState)),
            "startedAt": lambda n : setattr(self, 'started_at', n.get_datetime_value()),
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
        writer.write_object_value("counts", self.counts)
        writer.write_object_value("error", self.error)
        writer.write_datetime_value("finishedAt", self.finished_at)
        writer.write_str_value("id", self.id)
        writer.write_enum_value("kind", self.kind)
        writer.write_object_value("lastSkipped", self.last_skipped)
        writer.write_enum_value("runState", self.run_state)
        writer.write_datetime_value("startedAt", self.started_at)
        writer.write_additional_data_value(self.additional_data)
    

