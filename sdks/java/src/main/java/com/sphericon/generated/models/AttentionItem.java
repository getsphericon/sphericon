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
 * One current item in the Workspace&apos;s Needs attention report.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AttentionItem implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AttentionItem} and sets the default values.
     */
    public AttentionItem() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AttentionItem}
     */
    @jakarta.annotation.Nonnull
    public static AttentionItem createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AttentionItem();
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
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(AttentionKind::forValue)); });
        deserializerMap.put("object", (n) -> { this.setObject(n.getObjectValue(AttentionObject::createFromDiscriminatorValue)); });
        deserializerMap.put("severity", (n) -> { this.setSeverity(n.getEnumValue(AttentionSeverity::forValue)); });
        deserializerMap.put("since", (n) -> { this.setSince(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. What a Needs attention item is about
     * @return a {@link AttentionKind}
     */
    @jakarta.annotation.Nullable
    public AttentionKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the object property value. The affected object, null when the console&apos;s item has no individual object.
     * @return a {@link AttentionObject}
     */
    @jakarta.annotation.Nullable
    public AttentionObject getObject() {
        return this.backingStore.get("object");
    }
    /**
     * Gets the severity property value. What happens to sending now; the list orders items by it, most urgent first. A closed set:`blocked` (some mail does not go out at all), `degraded` (mail goes out later, in part or atrisk) and `notice` (sending is not hurt now: something failed or switched itself off).
     * @return a {@link AttentionSeverity}
     */
    @jakarta.annotation.Nullable
    public AttentionSeverity getSeverity() {
        return this.backingStore.get("severity");
    }
    /**
     * Gets the since property value. When the problem began, when known.
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getSince() {
        return this.backingStore.get("since");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("kind", this.getKind());
        writer.writeObjectValue("object", this.getObject());
        writer.writeEnumValue("severity", this.getSeverity());
        writer.writeObjectValue("since", this.getSince());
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
     * Sets the kind property value. What a Needs attention item is about
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final AttentionKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the object property value. The affected object, null when the console&apos;s item has no individual object.
     * @param value Value to set for the object property.
     */
    public void setObject(@jakarta.annotation.Nullable final AttentionObject value) {
        this.backingStore.set("object", value);
    }
    /**
     * Sets the severity property value. What happens to sending now; the list orders items by it, most urgent first. A closed set:`blocked` (some mail does not go out at all), `degraded` (mail goes out later, in part or atrisk) and `notice` (sending is not hurt now: something failed or switched itself off).
     * @param value Value to set for the severity property.
     */
    public void setSeverity(@jakarta.annotation.Nullable final AttentionSeverity value) {
        this.backingStore.set("severity", value);
    }
    /**
     * Sets the since property value. When the problem began, when known.
     * @param value Value to set for the since property.
     */
    public void setSince(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("since", value);
    }
}
