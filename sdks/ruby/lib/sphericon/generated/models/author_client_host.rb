# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes AuthorClientHostMember1, string
      class AuthorClientHost
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Composed type representation for type AuthorClientHostMember1
        def author_client_host_member1
          @backing_store.get("AuthorClient_hostMember1")
        end

        def author_client_host_member1=(value)
          @backing_store.set("AuthorClient_hostMember1", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type string
        def string
          @backing_store.get("string")
        end

        def string=(value)
          @backing_store.set("string", value)
        end

        # Instantiates a new AuthorClientHost and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a author_client_host
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = AuthorClientHost.new
          val_string = parse_node.get_string_value
          if !val_string.nil?
            result.string = val_string
          else
            result.author_client_host_member1 = Sphericon::Generated::Models::AuthorClientHostMember1.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("AuthorClient_hostMember1")) if @backing_store.get("AuthorClient_hostMember1")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          if !@backing_store.get("string").nil?
            writer.write_string_value(nil, @backing_store.get("string"))
          else
            composed_values = [@backing_store.get("AuthorClient_hostMember1")].compact
            writer.write_object_value(nil, *composed_values) unless composed_values.empty?
          end
        end
      end
    end
  end
end
