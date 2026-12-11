# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # What a person approves when they schedule or send a broadcast (ADR 0132): who wrote it since it was last scheduled or sent, and who last changed its segment. It refuses what Schedule and Send would refuse for the audience and the From: a draft whose audience is not chosen, or an email broadcast whose From is on no verified sending domain, has none.
      class BroadcastReview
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

        # Every author of a change to the broadcast since it was last scheduled or sent, earliest first
        def authors
          @backing_store.get("authors")
        end

        def authors=(value)
          @backing_store.set("authors", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Every host the broadcast's links and images reach, each once and by name, then the links whose host is decided per recipient
        def hosts
          @backing_store.get("hosts")
        end

        def hosts=(value)
          @backing_store.set("hosts", value)
        end

        # The broadcast's revision the review was computed on (ADR 0119): Schedule and Send name the revision they approve
        def revision
          @backing_store.get("revision")
        end

        def revision=(value)
          @backing_store.set("revision", value)
        end

        # Who last changed the segment the broadcast is sent to: its author with the latest write. Absent while no segment is chosen or when nobody wrote the segment
        def segment_author
          @backing_store.get("segmentAuthor")
        end

        def segment_author=(value)
          @backing_store.set("segmentAuthor", value)
        end

        # Instantiates a new BroadcastReview and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a broadcast_review
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          BroadcastReview.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "authors" => ->(n) { @backing_store.set("authors", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::Author.create_from_discriminator_value(pn) })) },
            "hosts" => ->(n) { @backing_store.set("hosts", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ReviewHost.create_from_discriminator_value(pn) })) },
            "revision" => ->(n) { @backing_store.set("revision", n.get_number_value) },
            "segmentAuthor" => ->(n) { @backing_store.set("segmentAuthor", n.get_object_value(->(pn) { Sphericon::Generated::Models::Author.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_object_values("authors", @backing_store.get("authors"))
          writer.write_collection_of_object_values("hosts", @backing_store.get("hosts"))
          writer.write_number_value("revision", @backing_store.get("revision"))
          writer.write_object_value("segmentAuthor", @backing_store.get("segmentAuthor"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
