# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      class SyncRun
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # What the run has applied up to its last committed page.
        def counts
          @backing_store.get("counts")
        end

        def counts=(value)
          @backing_store.set("counts", value)
        end

        # The last failed read: of a failed run, or of a running one that waits to try again.
        def error
          @backing_store.get("error")
        end

        def error=(value)
          @backing_store.set("error", value)
        end

        # Left out while the run goes on.
        def finished_at
          @backing_store.get("finishedAt")
        end

        def finished_at=(value)
          @backing_store.set("finishedAt", value)
        end

        # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # What started a Sync run: a Member's import, or the schedule's reconciliation.
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The last record of the run the app refused. The run skipped it and went on.
        def last_skipped
          @backing_store.get("lastSkipped")
        end

        def last_skipped=(value)
          @backing_store.set("lastSkipped", value)
        end

        # Where a Sync run stands, or how it ended.
        def run_state
          @backing_store.get("runState")
        end

        def run_state=(value)
          @backing_store.set("runState", value)
        end

        # The startedAt property
        def started_at
          @backing_store.get("startedAt")
        end

        def started_at=(value)
          @backing_store.set("startedAt", value)
        end

        # Instantiates a new SyncRun and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a sync_run
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SyncRun.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "counts" => ->(n) { @backing_store.set("counts", n.get_object_value(->(pn) { Sphericon::Generated::Models::StreamImportProgress.create_from_discriminator_value(pn) })) },
            "error" => ->(n) { @backing_store.set("error", n.get_object_value(->(pn) { Sphericon::Generated::Models::SyncRunError.create_from_discriminator_value(pn) })) },
            "finishedAt" => ->(n) { @backing_store.set("finishedAt", n.get_date_time_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::SyncRunKind)) },
            "lastSkipped" => ->(n) { @backing_store.set("lastSkipped", n.get_object_value(->(pn) { Sphericon::Generated::Models::SyncRunSkippedRecord.create_from_discriminator_value(pn) })) },
            "runState" => ->(n) { @backing_store.set("runState", n.get_enum_value(Sphericon::Generated::Models::SyncRunState)) },
            "startedAt" => ->(n) { @backing_store.set("startedAt", n.get_date_time_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("counts", @backing_store.get("counts"))
          writer.write_object_value("error", @backing_store.get("error"))
          writer.write_date_time_value("finishedAt", @backing_store.get("finishedAt"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_object_value("lastSkipped", @backing_store.get("lastSkipped"))
          writer.write_enum_value("runState", @backing_store.get("runState"))
          writer.write_date_time_value("startedAt", @backing_store.get("startedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
