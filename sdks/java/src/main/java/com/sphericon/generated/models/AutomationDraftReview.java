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
 * What a person approves when they publish an automation (ADR 0132): who wrote its draft since it was last published, and the hosts it reaches. It warns and never blocks.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationDraftReview implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationDraftReview} and sets the default values.
     */
    public AutomationDraftReview() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationDraftReview}
     */
    @jakarta.annotation.Nonnull
    public static AutomationDraftReview createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationDraftReview();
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
     * Gets the authors property value. Every author of a change to the automation&apos;s draft since it was last published, earliest first; none when it has no draft
     * @return a {@link java.util.List<Author>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<Author> getAuthors() {
        return this.backingStore.get("authors");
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
        deserializerMap.put("authors", (n) -> { this.setAuthors(n.getCollectionOfObjectValues(Author::createFromDiscriminatorValue)); });
        deserializerMap.put("hosts", (n) -> { this.setHosts(n.getCollectionOfObjectValues(ReviewHost::createFromDiscriminatorValue)); });
        deserializerMap.put("revision", (n) -> { this.setRevision(n.getIntegerValue()); });
        deserializerMap.put("structuralWarnings", (n) -> { this.setStructuralWarnings(n.getCollectionOfObjectValues(AutomationStructuralWarning::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the hosts property value. Every host the links and images of the draft&apos;s messages reach (the live version&apos;s when it has no draft), and the host of every HTTP step URL the draft adds against the live version, each once and by name, then the links whose host is decided per recipient. An HTTP step shows only its host, never its URL
     * @return a {@link java.util.List<ReviewHost>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ReviewHost> getHosts() {
        return this.backingStore.get("hosts");
    }
    /**
     * Gets the revision property value. The automation&apos;s revision the review was computed on (ADR 0119): Publish names the revision it approves
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRevision() {
        return this.backingStore.get("revision");
    }
    /**
     * Gets the structuralWarnings property value. Structural warnings of the definition this review would publish. A warning alone never blocks Publish.
     * @return a {@link java.util.List<AutomationStructuralWarning>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationStructuralWarning> getStructuralWarnings() {
        return this.backingStore.get("structuralWarnings");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeCollectionOfObjectValues("authors", this.getAuthors());
        writer.writeCollectionOfObjectValues("hosts", this.getHosts());
        writer.writeIntegerValue("revision", this.getRevision());
        writer.writeCollectionOfObjectValues("structuralWarnings", this.getStructuralWarnings());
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
     * Sets the authors property value. Every author of a change to the automation&apos;s draft since it was last published, earliest first; none when it has no draft
     * @param value Value to set for the authors property.
     */
    public void setAuthors(@jakarta.annotation.Nullable final java.util.List<Author> value) {
        this.backingStore.set("authors", value);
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
     * Sets the hosts property value. Every host the links and images of the draft&apos;s messages reach (the live version&apos;s when it has no draft), and the host of every HTTP step URL the draft adds against the live version, each once and by name, then the links whose host is decided per recipient. An HTTP step shows only its host, never its URL
     * @param value Value to set for the hosts property.
     */
    public void setHosts(@jakarta.annotation.Nullable final java.util.List<ReviewHost> value) {
        this.backingStore.set("hosts", value);
    }
    /**
     * Sets the revision property value. The automation&apos;s revision the review was computed on (ADR 0119): Publish names the revision it approves
     * @param value Value to set for the revision property.
     */
    public void setRevision(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("revision", value);
    }
    /**
     * Sets the structuralWarnings property value. Structural warnings of the definition this review would publish. A warning alone never blocks Publish.
     * @param value Value to set for the structuralWarnings property.
     */
    public void setStructuralWarnings(@jakarta.annotation.Nullable final java.util.List<AutomationStructuralWarning> value) {
        this.backingStore.set("structuralWarnings", value);
    }
}
