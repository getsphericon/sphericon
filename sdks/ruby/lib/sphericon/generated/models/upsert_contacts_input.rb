# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Request body for upserting contacts in batch
      class UpsertContactsInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Load history: the contacts, their tags and their consent are written as in any other call, butthe events this records are history, so segments see them and no Automation, Rule or webhookendpoint reacts to them. Use it to bring the contacts of an earlier system into a new setup,then their events with `backfill` on `POST /events`. Defaults to false.
        def backfill
          @backing_store.get("backfill")
        end

        def backfill=(value)
          @backing_store.set("backfill", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Contacts to upsert, at most 1000
        def contacts
          @backing_store.get("contacts")
        end

        def contacts=(value)
          @backing_store.set("contacts", value)
        end

        # Instantiates a new UpsertContactsInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a upsert_contacts_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          UpsertContactsInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "backfill" => ->(n) { @backing_store.set("backfill", n.get_boolean_value) },
            "contacts" => ->(n) { @backing_store.set("contacts", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::UpsertContactInput.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_boolean_value("backfill", @backing_store.get("backfill"))
          writer.write_collection_of_object_values("contacts", @backing_store.get("contacts"))
        end
      end
    end
  end
end
