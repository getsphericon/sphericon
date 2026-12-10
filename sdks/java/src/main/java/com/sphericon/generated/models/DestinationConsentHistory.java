package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.ComposedTypeWrapper;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.ParseNodeHelper;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * The Consent history of one Destination of the Contact&apos;s on a Channel, current or past
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class DestinationConsentHistory implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link DestinationConsentHistory} and sets the default values.
     */
    public DestinationConsentHistory() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link DestinationConsentHistory}
     */
    @jakarta.annotation.Nonnull
    public static DestinationConsentHistory createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new DestinationConsentHistory();
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the current property value. Whether the Contact holds the Destination now: false for an address an Update replaced or a key a Merge dropped
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getCurrent() {
        return this.backingStore.get("current");
    }
    /**
     * Gets the destination property value. The Destination: an email address, a number in E.164, a Telegram user id; null on `telegram` for facts of a Telegram user the Contact has no chat with and no row names
     * @return a {@link DestinationConsentHistoryDestination}
     */
    @jakarta.annotation.Nullable
    public DestinationConsentHistoryDestination getDestination() {
        return this.backingStore.get("destination");
    }
    /**
     * Gets the entries property value. The Destination&apos;s facts in the order they occurred
     * @return a {@link java.util.List<ConsentHistoryEntry>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ConsentHistoryEntry> getEntries() {
        return this.backingStore.get("entries");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("current", (n) -> { this.setCurrent(n.getBooleanValue()); });
        deserializerMap.put("destination", (n) -> { this.setDestination(n.getObjectValue(DestinationConsentHistoryDestination::createFromDiscriminatorValue)); });
        deserializerMap.put("entries", (n) -> { this.setEntries(n.getCollectionOfObjectValues(ConsentHistoryEntry::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeBooleanValue("current", this.getCurrent());
        writer.writeObjectValue("destination", this.getDestination());
        writer.writeCollectionOfObjectValues("entries", this.getEntries());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the current property value. Whether the Contact holds the Destination now: false for an address an Update replaced or a key a Merge dropped
     * @param value Value to set for the current property.
     */
    public void setCurrent(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("current", value);
    }
    /**
     * Sets the destination property value. The Destination: an email address, a number in E.164, a Telegram user id; null on `telegram` for facts of a Telegram user the Contact has no chat with and no row names
     * @param value Value to set for the destination property.
     */
    public void setDestination(@jakarta.annotation.Nullable final DestinationConsentHistoryDestination value) {
        this.backingStore.set("destination", value);
    }
    /**
     * Sets the entries property value. The Destination&apos;s facts in the order they occurred
     * @param value Value to set for the entries property.
     */
    public void setEntries(@jakarta.annotation.Nullable final java.util.List<ConsentHistoryEntry> value) {
        this.backingStore.set("entries", value);
    }
    /**
     * Composed type wrapper for classes {@link DestinationConsentHistoryDestinationMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class DestinationConsentHistoryDestination implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link DestinationConsentHistoryDestination} and sets the default values.
         */
        public DestinationConsentHistoryDestination() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link DestinationConsentHistoryDestination}
         */
        @jakarta.annotation.Nonnull
        public static DestinationConsentHistoryDestination createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final DestinationConsentHistoryDestination result = new DestinationConsentHistoryDestination();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setDestinationConsentHistoryDestinationMember1(new DestinationConsentHistoryDestinationMember1());
            }
            return result;
        }
        /**
         * Gets the backingStore property value. Stores model information.
         * @return a {@link BackingStore}
         */
        @jakarta.annotation.Nonnull
        public BackingStore getBackingStore() {
            return this.backingStore;
        }
        /**
         * Gets the DestinationConsentHistory_destinationMember1 property value. Composed type representation for type {@link DestinationConsentHistoryDestinationMember1}
         * @return a {@link DestinationConsentHistoryDestinationMember1}
         */
        @jakarta.annotation.Nullable
        public DestinationConsentHistoryDestinationMember1 getDestinationConsentHistoryDestinationMember1() {
            return this.backingStore.get("destinationConsentHistoryDestinationMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getDestinationConsentHistoryDestinationMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getDestinationConsentHistoryDestinationMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the string property value. Composed type representation for type {@link String}
         * @return a {@link String}
         */
        @jakarta.annotation.Nullable
        public String getString() {
            return this.backingStore.get("string");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getDestinationConsentHistoryDestinationMember1());
            }
        }
        /**
         * Sets the backingStore property value. Stores model information.
         * @param value Value to set for the backingStore property.
         */
        public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
            Objects.requireNonNull(value);
            this.backingStore = value;
        }
        /**
         * Sets the DestinationConsentHistory_destinationMember1 property value. Composed type representation for type {@link DestinationConsentHistoryDestinationMember1}
         * @param value Value to set for the DestinationConsentHistory_destinationMember1 property.
         */
        public void setDestinationConsentHistoryDestinationMember1(@jakarta.annotation.Nullable final DestinationConsentHistoryDestinationMember1 value) {
            this.backingStore.set("destinationConsentHistoryDestinationMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
}
