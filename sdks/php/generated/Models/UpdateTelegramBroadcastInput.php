<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Request body for updating a draft Telegram broadcast: an omitted field keeps its value, null clears it
*/
class UpdateTelegramBroadcastInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new UpdateTelegramBroadcastInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return UpdateTelegramBroadcastInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): UpdateTelegramBroadcastInput {
        return new UpdateTelegramBroadcastInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the content property value. What the broadcast says; an omitted field of it keeps its value. Omitted keeps the content.
     * @return TelegramBroadcastContentInput|null
    */
    public function getContent(): ?TelegramBroadcastContentInput {
        $val = $this->getBackingStore()->get('content');
        if (is_null($val) || $val instanceof TelegramBroadcastContentInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'content'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'content' => fn(ParseNode $n) => $o->setContent($n->getObjectValue([TelegramBroadcastContentInput::class, 'createFromDiscriminatorValue'])),
            'integrationId' => fn(ParseNode $n) => $o->setIntegrationId($n->getStringValue()),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'revision' => fn(ParseNode $n) => $o->setRevision($n->getIntegerValue()),
            'segmentId' => fn(ParseNode $n) => $o->setSegmentId($n->getStringValue()),
        ];
    }

    /**
     * Gets the integrationId property value. Sending integration, of the broadcast's Channel; null means the Channel's default. A change to an archived integration, or to one of another Channel, is refused with 422; the stored one written again is kept.
     * @return string|null
    */
    public function getIntegrationId(): ?string {
        $val = $this->getBackingStore()->get('integrationId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'integrationId'");
    }

    /**
     * Gets the name property value. Internal broadcast name
     * @return string|null
    */
    public function getName(): ?string {
        $val = $this->getBackingStore()->get('name');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'name'");
    }

    /**
     * Gets the revision property value. The broadcast's `revision` the edit was made on (ADR 0119): the one it was read with
     * @return int|null
    */
    public function getRevision(): ?int {
        $val = $this->getBackingStore()->get('revision');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revision'");
    }

    /**
     * Gets the segmentId property value. The segment the broadcast goes to. A change to an archived segment is refused with 422; the stored one written again is kept, archived or not.
     * @return string|null
    */
    public function getSegmentId(): ?string {
        $val = $this->getBackingStore()->get('segmentId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'segmentId'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('content', $this->getContent());
        $writer->writeStringValue('integrationId', $this->getIntegrationId());
        $writer->writeStringValue('name', $this->getName());
        $writer->writeIntegerValue('revision', $this->getRevision());
        $writer->writeStringValue('segmentId', $this->getSegmentId());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the content property value. What the broadcast says; an omitted field of it keeps its value. Omitted keeps the content.
     * @param TelegramBroadcastContentInput|null $value Value to set for the content property.
    */
    public function setContent(?TelegramBroadcastContentInput $value): void {
        $this->getBackingStore()->set('content', $value);
    }

    /**
     * Sets the integrationId property value. Sending integration, of the broadcast's Channel; null means the Channel's default. A change to an archived integration, or to one of another Channel, is refused with 422; the stored one written again is kept.
     * @param string|null $value Value to set for the integrationId property.
    */
    public function setIntegrationId(?string $value): void {
        $this->getBackingStore()->set('integrationId', $value);
    }

    /**
     * Sets the name property value. Internal broadcast name
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the revision property value. The broadcast's `revision` the edit was made on (ADR 0119): the one it was read with
     * @param int|null $value Value to set for the revision property.
    */
    public function setRevision(?int $value): void {
        $this->getBackingStore()->set('revision', $value);
    }

    /**
     * Sets the segmentId property value. The segment the broadcast goes to. A change to an archived segment is refused with 422; the stored one written again is kept, archived or not.
     * @param string|null $value Value to set for the segmentId property.
    */
    public function setSegmentId(?string $value): void {
        $this->getBackingStore()->set('segmentId', $value);
    }

}
