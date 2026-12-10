<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * A Step that sends a Telegram message, as a request writes it
*/
class TelegramStepInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new TelegramStepInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return TelegramStepInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): TelegramStepInput {
        return new TelegramStepInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the buttons property value. Up to 8 link buttons under the message, one per row, in order.
     * @return array<TelegramButtonInput>|null
    */
    public function getButtons(): ?array {
        $val = $this->getBackingStore()->get('buttons');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, TelegramButtonInput::class);
            /** @var array<TelegramButtonInput>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'buttons'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'buttons' => fn(ParseNode $n) => $o->setButtons($n->getCollectionOfObjectValues([TelegramButtonInput::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'imageUrl' => fn(ParseNode $n) => $o->setImageUrl($n->getStringValue()),
            'integrationId' => fn(ParseNode $n) => $o->setIntegrationId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'linkPreview' => fn(ParseNode $n) => $o->setLinkPreview($n->getBooleanValue()),
            'text' => fn(ParseNode $n) => $o->setText($n->getStringValue()),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(TelegramStepInput_type::class)),
            'unsubscribeButton' => fn(ParseNode $n) => $o->setUnsubscribeButton($n->getStringValue()),
        ];
    }

    /**
     * Gets the id property value. The Step's id; omitted, the Step is given one
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the imageUrl property value. An https image sent with the message; the text becomes its caption. Omitted or empty for a text message.
     * @return string|null
    */
    public function getImageUrl(): ?string {
        $val = $this->getBackingStore()->get('imageUrl');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'imageUrl'");
    }

    /**
     * Gets the integrationId property value. The Integration the Step sends through, of the Telegram Channel; null or omitted is the Channel's default
     * @return EntityId|null
    */
    public function getIntegrationId(): ?EntityId {
        $val = $this->getBackingStore()->get('integrationId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'integrationId'");
    }

    /**
     * Gets the linkPreview property value. Whether a link in the text unfolds a preview. On when omitted; no effect with an image.
     * @return bool|null
    */
    public function getLinkPreview(): ?bool {
        $val = $this->getBackingStore()->get('linkPreview');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'linkPreview'");
    }

    /**
     * Gets the text property value. The message, as on a stored Telegram Step. Up to 4096 characters as written, or 1024 with an image (its caption): publishing a longer one is refused.
     * @return string|null
    */
    public function getText(): ?string {
        $val = $this->getBackingStore()->get('text');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'text'");
    }

    /**
     * Gets the type property value. The type property
     * @return TelegramStepInput_type|null
    */
    public function getType(): ?TelegramStepInput_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof TelegramStepInput_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Gets the unsubscribeButton property value. The label of an unsubscribe button under the message, up to 64 characters. Pressing it is the person's Channel-wide Telegram opt-out; empty or omitted adds no button.
     * @return string|null
    */
    public function getUnsubscribeButton(): ?string {
        $val = $this->getBackingStore()->get('unsubscribeButton');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unsubscribeButton'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfObjectValues('buttons', $this->getButtons());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeStringValue('imageUrl', $this->getImageUrl());
        $writer->writeObjectValue('integrationId', $this->getIntegrationId());
        $writer->writeBooleanValue('linkPreview', $this->getLinkPreview());
        $writer->writeStringValue('text', $this->getText());
        $writer->writeEnumValue('type', $this->getType());
        $writer->writeStringValue('unsubscribeButton', $this->getUnsubscribeButton());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the buttons property value. Up to 8 link buttons under the message, one per row, in order.
     * @param array<TelegramButtonInput>|null $value Value to set for the buttons property.
    */
    public function setButtons(?array $value): void {
        $this->getBackingStore()->set('buttons', $value);
    }

    /**
     * Sets the id property value. The Step's id; omitted, the Step is given one
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the imageUrl property value. An https image sent with the message; the text becomes its caption. Omitted or empty for a text message.
     * @param string|null $value Value to set for the imageUrl property.
    */
    public function setImageUrl(?string $value): void {
        $this->getBackingStore()->set('imageUrl', $value);
    }

    /**
     * Sets the integrationId property value. The Integration the Step sends through, of the Telegram Channel; null or omitted is the Channel's default
     * @param EntityId|null $value Value to set for the integrationId property.
    */
    public function setIntegrationId(?EntityId $value): void {
        $this->getBackingStore()->set('integrationId', $value);
    }

    /**
     * Sets the linkPreview property value. Whether a link in the text unfolds a preview. On when omitted; no effect with an image.
     * @param bool|null $value Value to set for the linkPreview property.
    */
    public function setLinkPreview(?bool $value): void {
        $this->getBackingStore()->set('linkPreview', $value);
    }

    /**
     * Sets the text property value. The message, as on a stored Telegram Step. Up to 4096 characters as written, or 1024 with an image (its caption): publishing a longer one is refused.
     * @param string|null $value Value to set for the text property.
    */
    public function setText(?string $value): void {
        $this->getBackingStore()->set('text', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param TelegramStepInput_type|null $value Value to set for the type property.
    */
    public function setType(?TelegramStepInput_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

    /**
     * Sets the unsubscribeButton property value. The label of an unsubscribe button under the message, up to 64 characters. Pressing it is the person's Channel-wide Telegram opt-out; empty or omitted adds no button.
     * @param string|null $value Value to set for the unsubscribeButton property.
    */
    public function setUnsubscribeButton(?string $value): void {
        $this->getBackingStore()->set('unsubscribeButton', $value);
    }

}
