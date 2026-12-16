package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * A Contact&apos;s consent on every Channel it has, or had, a Destination on
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ContactConsent implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ContactConsent} and sets the default values.
     */
    public ContactConsent() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ContactConsent}
     */
    @jakarta.annotation.Nonnull
    public static ContactConsent createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ContactConsent();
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
     * Gets the automations property value. Every Automation a Sending source or a message of the read names, by id, so a reader names them without reading each
     * @return a {@link java.util.List<ConsentAutomation>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ConsentAutomation> getAutomations() {
        return this.backingStore.get("automations");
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
     * Gets the broadcasts property value. Every Broadcast a message of the read names, by id
     * @return a {@link java.util.List<ConsentBroadcast>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ConsentBroadcast> getBroadcasts() {
        return this.backingStore.get("broadcasts");
    }
    /**
     * Gets the channels property value. One entry per Channel the Contact has a Destination on, or had one whose consent facts are kept, in the order email, sms, telegram; empty when it has none. An entry of a Channel the Contact has no Destination on now reads `none` with only its history
     * @return a {@link java.util.List<ChannelConsent>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ChannelConsent> getChannels() {
        return this.backingStore.get("channels");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("automations", (n) -> { this.setAutomations(n.getCollectionOfObjectValues(ConsentAutomation::createFromDiscriminatorValue)); });
        deserializerMap.put("broadcasts", (n) -> { this.setBroadcasts(n.getCollectionOfObjectValues(ConsentBroadcast::createFromDiscriminatorValue)); });
        deserializerMap.put("channels", (n) -> { this.setChannels(n.getCollectionOfObjectValues(ChannelConsent::createFromDiscriminatorValue)); });
        deserializerMap.put("topics", (n) -> { this.setTopics(n.getCollectionOfObjectValues(ConsentTopic::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the topics property value. Every Topic a Sending source of the read names, by id, with the name it has now
     * @return a {@link java.util.List<ConsentTopic>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ConsentTopic> getTopics() {
        return this.backingStore.get("topics");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeCollectionOfObjectValues("automations", this.getAutomations());
        writer.writeCollectionOfObjectValues("broadcasts", this.getBroadcasts());
        writer.writeCollectionOfObjectValues("channels", this.getChannels());
        writer.writeCollectionOfObjectValues("topics", this.getTopics());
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
     * Sets the automations property value. Every Automation a Sending source or a message of the read names, by id, so a reader names them without reading each
     * @param value Value to set for the automations property.
     */
    public void setAutomations(@jakarta.annotation.Nullable final java.util.List<ConsentAutomation> value) {
        this.backingStore.set("automations", value);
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
     * Sets the broadcasts property value. Every Broadcast a message of the read names, by id
     * @param value Value to set for the broadcasts property.
     */
    public void setBroadcasts(@jakarta.annotation.Nullable final java.util.List<ConsentBroadcast> value) {
        this.backingStore.set("broadcasts", value);
    }
    /**
     * Sets the channels property value. One entry per Channel the Contact has a Destination on, or had one whose consent facts are kept, in the order email, sms, telegram; empty when it has none. An entry of a Channel the Contact has no Destination on now reads `none` with only its history
     * @param value Value to set for the channels property.
     */
    public void setChannels(@jakarta.annotation.Nullable final java.util.List<ChannelConsent> value) {
        this.backingStore.set("channels", value);
    }
    /**
     * Sets the topics property value. Every Topic a Sending source of the read names, by id, with the name it has now
     * @param value Value to set for the topics property.
     */
    public void setTopics(@jakarta.annotation.Nullable final java.util.List<ConsentTopic> value) {
        this.backingStore.set("topics", value);
    }
}
