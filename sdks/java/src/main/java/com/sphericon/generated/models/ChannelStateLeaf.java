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
 * A test of the Contact&apos;s Channel state on one Channel (ADR 0213), read live as a Broadcast meetsit: is holds where the state is one of `states`, isNot where it is none of them, so a test and itsnegation split every Contact. A Contact without a Destination on the Channel is `none`; on Telegrama Contact reads as its chat that fares best. A phone that can be texted is `sms is may_receive`, aTelegram chat bound `telegram isNot none`.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ChannelStateLeaf implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ChannelStateLeaf} and sets the default values.
     */
    public ChannelStateLeaf() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ChannelStateLeaf}
     */
    @jakarta.annotation.Nonnull
    public static ChannelStateLeaf createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ChannelStateLeaf();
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
     * Gets the channel property value. The Channel whose state is tested
     * @return a {@link ChannelStateChannel}
     */
    @jakarta.annotation.Nullable
    public ChannelStateChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(ChannelStateChannel::forValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(ChannelStateLeafKind::forValue)); });
        deserializerMap.put("operator", (n) -> { this.setOperator(n.getEnumValue(ChannelStateOperator::forValue)); });
        deserializerMap.put("states", (n) -> { this.setStates(n.getCollectionOfEnumValues(ChannelState::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link ChannelStateLeafKind}
     */
    @jakarta.annotation.Nullable
    public ChannelStateLeafKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the operator property value. Whether the state is one of the states, or none of them
     * @return a {@link ChannelStateOperator}
     */
    @jakarta.annotation.Nullable
    public ChannelStateOperator getOperator() {
        return this.backingStore.get("operator");
    }
    /**
     * Gets the states property value. The states compared with
     * @return a {@link java.util.List<ChannelState>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ChannelState> getStates() {
        return this.backingStore.get("states");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeEnumValue("operator", this.getOperator());
        writer.writeCollectionOfEnumValues("states", this.getStates());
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
     * Sets the channel property value. The Channel whose state is tested
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final ChannelStateChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final ChannelStateLeafKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the operator property value. Whether the state is one of the states, or none of them
     * @param value Value to set for the operator property.
     */
    public void setOperator(@jakarta.annotation.Nullable final ChannelStateOperator value) {
        this.backingStore.set("operator", value);
    }
    /**
     * Sets the states property value. The states compared with
     * @param value Value to set for the states property.
     */
    public void setStates(@jakarta.annotation.Nullable final java.util.List<ChannelState> value) {
        this.backingStore.set("states", value);
    }
}
